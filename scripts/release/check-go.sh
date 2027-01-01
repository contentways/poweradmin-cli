#!/usr/bin/env bash
# Dependabot maintains modules. Check the compiler patch level separately.
set -euo pipefail

version=$(awk '$1 == "go" {print $2}' go.mod)
series=${version%.*}
latest=$(curl --fail --silent --show-error --retry 3 'https://go.dev/dl/?mode=json' |
  jq -er --arg prefix "go$series." 'first(.[] | select(.stable and (.version | startswith($prefix))) | .version) // error("Go release series no longer supported")')
if [[ go$version != "$latest" ]]; then
  echo "::error::Update go.mod from go$version to $latest"
  exit 1
fi
echo "Using $latest"
