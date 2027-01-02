#!/usr/bin/env bash
# Update only the four archive URLs and checksums. Never evaluate tap Ruby
# in a job with write access to another repository.
set -euo pipefail
source scripts/release/version.sh

tag=$GITHUB_REF_NAME
valid_tag "$tag" || { echo "Invalid release tag: $tag" >&2; exit 1; }
if [[ $tag == *-* ]] || ! is_latest; then
  echo "Skipping Homebrew for $tag"
  exit 0
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
# The GitHub job emitted this digest after verifying the published downloads
# and their Cosign signature. Refuse a missing or subsequently replaced file.
[[ $MANIFEST_SHA256 =~ ^[0-9a-f]{64}$ ]]
gh release download "$tag" -R "$GITHUB_REPOSITORY" -p checksums.txt
echo "$MANIFEST_SHA256  checksums.txt" | sha256sum --strict -c -

# Read both the file and its parent commit from the same snapshot.
GH_TOKEN=${HOMEBREW_TAP_TOKEN:?Set HOMEBREW_TAP_TOKEN to a token with contents write access to contentways/homebrew-tap}
export GH_TOKEN
gh api graphql -f query='
  query {
    repository(owner: "contentways", name: "homebrew-tap") {
      ref(qualifiedName: "refs/heads/main") {
        target { ... on Commit {
          oid
          file(path: "Formula/poweradmin-cli.rb") { object { ... on Blob { text } } }
        } }
      }
    }
  }' --jq '.data.repository.ref.target' > tap.json
head=$(jq -er '.oid' tap.json)
[[ $head =~ ^[0-9a-f]{40}$ ]]
jq -ej '.file.object.text' tap.json > original.rb

base=https://github.com/contentways/poweradmin-cli/releases/download
current=$(awk -F/ '/^ *url "/ {print $(NF-1)}' original.rb | sort -u)
if ! valid_tag "$current" || [[ $current == *-* ]]; then
  echo "Unexpected tap version: $current" >&2
  exit 1
fi
if [[ $(printf '%s\n' "$current" "$tag" | newest_stable) != "$tag" ]]; then
  echo "Tap already contains a newer release ($current)"
  exit 0
fi

awk -v base="$base" -v old="$current" -v tag="$tag" '
  function fail(msg) { print msg > "/dev/stderr"; failed=1; exit 1 }
  FILENAME == ARGV[1] {
    if (NF != 2 || $2 in hashes || length($1) != 64 || $1 !~ /^[0-9a-f]+$/) fail("Invalid checksum entry")
    hashes[$2]=$1
    next
  }
  /^  on_macos do$/ { os="Darwin" }
  /^  on_linux do$/ { os="Linux" }
  /^    on_arm do$/ { arch="arm64" }
  /^    on_intel do$/ { arch="x86_64" }
  /^ *url "/ {
    file="poweradmin-cli_" os "_" arch ".tar.gz"
    if (!(file in hashes) || seen[file]++ || $2 != "\"" base "/" old "/" file "\"")
      fail("Unexpected or missing Homebrew archive: " file)
    print "      url \"" base "/" tag "/" file "\""
    if ((getline) <= 0 || length($2) != 66 || $0 !~ /^      sha256 "[0-9a-f]+"$/) fail("Unexpected sha256 line")
    $0="      sha256 \"" hashes[file] "\""
    count++
  }
  { print }
  END { if (!failed && count != 4) fail("Expected four platform archives") }
' checksums.txt original.rb > updated.rb

if cmp -s original.rb updated.rb; then
  echo "Homebrew already matches $tag"
  exit 0
fi
if [[ $current == "$tag" ]]; then
  echo "Refusing to replace existing Homebrew checksums for $tag" >&2
  exit 1
fi

contents=$(base64 -w0 updated.rb)
[[ -n $contents ]]
# GitHub signs the commit and atomically rejects it if main has advanced.
# shellcheck disable=SC2016 # GraphQL variables are bound by gh.
gh api graphql -f head="$head" -f contents="$contents" \
  -f title="poweradmin-cli ${tag#v}" -f query='
  mutation($head: GitObjectID!, $contents: Base64String!, $title: String!) {
    createCommitOnBranch(input: {
      branch: { repositoryNameWithOwner: "contentways/homebrew-tap", branchName: "main" }
      expectedHeadOid: $head
      message: { headline: $title }
      fileChanges: { additions: [{ path: "Formula/poweradmin-cli.rb", contents: $contents }] }
    }) { commit { url } }
  }' --jq '.data.createCommitOnBranch.commit.url' | grep -E '^https://github.com/contentways/homebrew-tap/commit/[0-9a-f]+$'
