#!/usr/bin/env bash
# Upload only to a draft. A retry verifies an already published release
# instead of replacing files that users may have downloaded.
set -euo pipefail
source scripts/release/version.sh

tag=$GITHUB_REF_NAME
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
(cd assets && sha256sum --strict -c checksums.txt)
awk -v heading="[$tag]" '/^## / { if (found) exit; found = (index($2, heading) == 1); next } found' \
  CHANGELOG.md > "$tmp/notes"
grep -q '[^[:space:]]' "$tmp/notes"

# List drafts as well. A network or permission failure must abort publication.
state=$(gh api --paginate "repos/$GITHUB_REPOSITORY/releases?per_page=100" \
  --jq ".[] | select(.tag_name == \"$tag\") | .draft")
if [[ -z $state ]]; then
  gh release create "$tag" --verify-tag --draft --title "$tag" --notes-file "$tmp/notes"
  state=true
fi
if [[ $state == true ]]; then
  gh release upload "$tag" assets/* --clobber
fi

# Check the actual downloads, including the signed checksum manifest.
gh release download "$tag" --dir "$tmp/download"
diff -u <(ls -1A assets) <(ls -1A "$tmp/download")
cmp assets/checksums.txt "$tmp/download/checksums.txt"
(cd "$tmp/download" && sha256sum --strict -c checksums.txt)
cosign verify-blob --bundle "$tmp/download/checksums.sigstore.json" \
  --certificate-identity "$IDENTITY" --certificate-oidc-issuer "$ISSUER" \
  "$tmp/download/checksums.txt"

if [[ $state == true ]]; then
  flags=(--latest=false)
  if [[ $tag == *-* ]]; then
    flags+=(--prerelease)
  elif is_latest; then
    flags=(--latest)
  fi
  gh release edit "$tag" --draft=false "${flags[@]}"
fi
gh release view "$tag" --json isDraft,url --jq 'select(.isDraft == false) | .url' | grep -E '^https://'
