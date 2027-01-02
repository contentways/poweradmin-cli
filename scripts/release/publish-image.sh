#!/usr/bin/env bash
# Copy the scanned index without changing its digest or dropping attestations.
set -euo pipefail
source scripts/release/version.sh

image=$1
version=${GITHUB_REF_NAME#v}
digest=$(skopeo inspect --raw oci-archive:image.tar | sha256sum | cut -d' ' -f1)
publish() {
  skopeo copy --all --preserve-digests oci-archive:image.tar "docker://$image:$1"
  local actual
  actual=$(skopeo inspect --raw "docker://$image:$1" | sha256sum | cut -d' ' -f1)
  [[ $actual == "$digest" ]]
}

# A partial retry can sign an existing identical index. Never replace a
# versioned image with a different build, even on a manual re-run.
error=$(mktemp)
trap 'rm -f "$error"' EXIT
if remote=$(skopeo inspect --raw "docker://$image:$version" 2>"$error" | sha256sum | cut -d' ' -f1); then
  if [[ $remote != "$digest" ]]; then
    echo "Refusing to overwrite $image:$version with a different digest" >&2
    exit 1
  fi
elif grep -Eqi 'manifest unknown|name unknown|manifest_unknown|name_unknown' "$error"; then
  publish "$version"
else
  cat "$error" >&2
  exit 1
fi
ref="$image@sha256:$digest"
cosign sign --yes "$ref"
# Registries can acknowledge a signature before it becomes readable. Retry
# only the lookup, keeping the digest and OIDC identity fixed on every attempt.
for delay in 2 4 8 16 32 0; do
  if cosign verify --certificate-identity "$IDENTITY" --certificate-oidc-issuer "$ISSUER" \
      "$ref" >/dev/null 2>"$error"; then
    break
  else
    status=$?
  fi
  if [[ $status != 10 || $delay == 0 ]] || ! grep -Fxq 'Error: no signatures found' "$error"; then
    cat "$error" >&2
    exit "$status"
  fi
  echo "Signature for $ref not visible yet. Retrying in ${delay}s." >&2
  sleep "$delay"
done
if is_latest; then
  publish latest
fi
echo "Verified $ref" >> "$GITHUB_STEP_SUMMARY"
