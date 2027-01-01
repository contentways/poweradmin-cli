#!/usr/bin/env bash
# Releaser-pleaser normally publishes an empty release on merge. Consume its
# pending label first so only the tag workflow can publish a GitHub release.
set -euo pipefail
source scripts/release/version.sh

repo="repos/$GITHUB_REPOSITORY"
pending=$(gh api --paginate "$repo/pulls?state=closed&base=main&per_page=100" \
  --jq '.[] | select(.merged_at and any(.labels[]; .name == "rp-release::pending")) |
        [.number, .head.repo.full_name, .head.ref, .merge_commit_sha, .title] | @tsv')
[[ -n $pending ]] || exit 0

while IFS=$'\t' read -r number owner branch sha title; do
  tag=${title#chore(main): release }
  [[ $owner == "$GITHUB_REPOSITORY" && $branch == releaser-pleaser--branches--main ]]
  [[ $title == "chore(main): release $tag" && $sha =~ ^[0-9a-f]{40}$ ]]
  valid_tag "$tag"
  # A retry may find a tag created before a label update failed. Never move it.
  existing=$(gh api "$repo/git/matching-refs/tags/$tag" --jq ".[] | select(.ref == \"refs/tags/$tag\") | .object.sha")
  if [[ -z $existing ]]; then
    gh api "$repo/git/refs" -f ref="refs/tags/$tag" -f sha="$sha" --silent
  elif [[ $existing != "$sha" ]]; then
    echo "Tag $tag already points to a different commit" >&2
    exit 1
  fi
  gh pr edit "$number" --remove-label rp-release::pending --add-label rp-release::tagged
done <<< "$pending"
echo "tagged=true" >> "$GITHUB_OUTPUT"
