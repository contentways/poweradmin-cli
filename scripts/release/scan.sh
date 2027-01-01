#!/usr/bin/env bash
# Materialize each platform explicitly. Trivy can otherwise scan the first
# manifest twice when the OCI archive contains a nested multi-platform index.
set -euo pipefail

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p reports
status=0
for arch in amd64 arm64; do
  report="reports/$arch.json"
  skopeo --override-os linux --override-arch "$arch" copy \
    "oci-archive:$1" "docker-archive:$tmp/$arch.tar"
  trivy image --input "$tmp/$arch.tar" --scanners vuln --format json --output "$report"
  jq -e --arg arch "$arch" '
    .Metadata.ImageConfig.architecture == $arch and
    any(.Results[]; .Target == "usr/local/bin/poweradmin")
  ' "$report" >/dev/null
  scripts/release/report.sh "$report" || status=1
done
exit "$status"
