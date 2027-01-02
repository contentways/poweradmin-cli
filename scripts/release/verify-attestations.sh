#!/usr/bin/env bash
# Check both links from each platform to its attestations. The OCI annotation
# locates the attestation manifest, and each in-toto subject must agree with it.
set -euo pipefail

archive=$1
index=$(skopeo inspect --raw "oci-archive:$archive")
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

read_blob() {
  local digest=$1
  [[ $digest =~ ^sha256:[0-9a-f]{64}$ ]] || return 1
  tar -xOf "$archive" "blobs/sha256/${digest#sha256:}" > "$tmp/blob" || return 1
  echo "${digest#sha256:}  $tmp/blob" | sha256sum --check --status || return 1
  cat "$tmp/blob"
}

for arch in amd64 arm64; do
  echo "Checking SPDX and SLSA subjects for linux/$arch"
  platform=$(jq -er --arg arch "$arch" '
    [.manifests[] | select(.platform.os == "linux" and .platform.architecture == $arch)]
    | select(length == 1) | .[0].digest' <<< "$index")
  [[ $platform =~ ^sha256:[0-9a-f]{64}$ ]]
  attestation=$(jq -er --arg platform "$platform" '
    [.manifests[] | select(.annotations["vnd.docker.reference.type"] == "attestation-manifest"
      and .annotations["vnd.docker.reference.digest"] == $platform)]
    | select(length == 1) | .[0].digest' <<< "$index")
  manifest=$(read_blob "$attestation")
  for predicate in https://spdx.dev/Document https://slsa.dev/provenance/v1; do
    layer=$(jq -er --arg type "$predicate" '
      [.layers[] | select(.annotations["in-toto.io/predicate-type"] == $type)]
      | select(length == 1) | .[0].digest' <<< "$manifest")
    if ! read_blob "$layer" | jq -e --arg type "$predicate" --arg digest "${platform#sha256:}" \
        -f scripts/release/subject.jq >/dev/null; then
      echo "Invalid $predicate for linux/$arch ($platform)" >&2
      exit 1
    fi
  done
done
