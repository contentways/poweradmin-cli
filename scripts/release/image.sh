#!/usr/bin/env bash
# Build the image from the same archives that users download.
set -euo pipefail

assets=$1
output=$2
context=$(mktemp -d)
trap 'rm -rf "$context"' EXIT

(cd "$assets" && sha256sum --strict -c checksums.txt)
for arch in amd64 arm64; do
  mkdir -p "$context/linux/$arch"
  tar -xzf "$assets/poweradmin-cli_Linux_${arch/amd64/x86_64}.tar.gz" \
    -C "$context/linux/$arch" poweradmin
done

docker buildx build --platform linux/amd64,linux/arm64 \
  --file Dockerfile --provenance=mode=max --sbom=true \
  --label "org.opencontainers.image.version=${VERSION:?}" \
  --label "org.opencontainers.image.revision=${GITHUB_SHA:?}" \
  --output "type=oci,dest=$output" "$context"
