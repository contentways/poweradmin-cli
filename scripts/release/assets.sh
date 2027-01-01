#!/usr/bin/env bash
# Keep the release inventory explicit. Missing targets must fail the build.
set -euo pipefail

mkdir assets
cp dist/poweradmin-cli_{Darwin,Linux}_{arm64,x86_64}.tar.gz \
   dist/poweradmin-cli_Windows_{arm64,x86_64}.zip dist/checksums.txt assets/
trivy rootfs --format spdx-json --output assets/sbom.spdx.json dist
jq -e 'any(.packages[]; .name | contains("poweradmin-go"))' assets/sbom.spdx.json >/dev/null
cd assets
# Check coverage as well as file integrity. A partial manifest can pass -c.
diff -u <(printf '%s\n' *.tar.gz *.zip | sort) <(awk '{print $2}' checksums.txt | sort)
sha256sum --strict -c checksums.txt
sha256sum sbom.spdx.json >> checksums.txt
