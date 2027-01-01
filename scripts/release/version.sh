#!/usr/bin/env bash
# Only publish canonical versions supported by the release PR generator.
valid_tag() {
  local n='(0|[1-9][0-9]*)'
  local pattern="^v$n\\.$n\\.$n(-(alpha|beta|rc)\\.$n)?$"
  [[ $1 =~ $pattern ]]
}

# Compare numeric components, ignoring pre-releases and non-version tags.
# Read tags from stdin so a failed API call cannot silently promote a release.
newest_stable() {
  jq -Rrs 'split("\n") | map(select(test("^v[0-9]+\\.[0-9]+\\.[0-9]+$"))) |
    max_by(.[1:] | split(".") | map(tonumber)) // empty'
}

is_latest() {
  local latest
  latest=$(gh api --paginate "repos/$GITHUB_REPOSITORY/tags?per_page=100" --jq '.[].name' | newest_stable) || exit 1
  [[ -n $latest && $latest == "$GITHUB_REF_NAME" ]]
}
