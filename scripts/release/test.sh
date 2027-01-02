#!/usr/bin/env bash
# Offline contract tests. Replace every command that could publish anything.
set -euo pipefail
source scripts/release/version.sh
scripts/release/test-homebrew.sh

for tag in v0.0.0 v3.10.1 v4.0.0-rc.0 v1.2.3-beta.1 v1.0.0-alpha.2; do
  valid_tag "$tag"
done
for tag in v1.0 v01.2.3 1.2.3 v3.0.0- v1.2.3-rc.01 'v1.2.3;exit' 'v1.2.3/other'; do
  if valid_tag "$tag"; then echo "Accepted $tag" >&2; exit 1; fi
done

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp -r scripts "$work/"
cd "$work"
export GITHUB_REPOSITORY=contentways/poweradmin-cli GITHUB_REF_NAME=v3.10.0
export GITHUB_STEP_SUMMARY="$work/summary" IDENTITY=test ISSUER=test
export GITHUB_OUTPUT="$work/output" GH_TOKEN=offline
export PATH="$work:$PATH"
mkdir assets
echo archive >assets/archive
(cd assets && sha256sum archive >checksums.txt)
echo signature >assets/checksums.sigstore.json
printf '## [%s](url)\n\nCLI changes\n' "$GITHUB_REF_NAME" >CHANGELOG.md

cat >gh <<'MOCK'
#!/usr/bin/env bash
echo "$*" >> calls
case "$*" in
  *'/tags?'*) printf 'v3.9.0\nv3.10.0\nv4.0.0-rc.0\n' ;;
  *'/pulls?'*) cat pending ;;
  *'/git/matching-refs/'*) echo "${EXISTING:-}" ;;
  *'/git/refs '*|'pr edit '*) ;;
  *'/releases?'*) echo "${DRAFT:-}" ;;
  'release create '*|'release upload '*|'release edit '*) ;;
  'release download '*) cp -r assets "${!#}"
    if [[ -n $CORRUPT ]]; then echo bad >"${!#}/archive"; fi ;;
  'release view '*) echo https://example.org ;;
  *) exit 2 ;;
esac
MOCK
cat >skopeo <<'MOCK'
#!/usr/bin/env bash
echo "$*" >> calls
if [[ $* == *docker://* && $1 == inspect && ! -f copied ]]; then
  case "$REMOTE" in
    missing) echo 'manifest unknown' >&2; exit 1 ;;
    denied) echo 'unauthorized' >&2; exit 1 ;;
    conflict) echo other; exit ;;
  esac
fi
if [[ $1 == copy ]]; then touch copied; else echo index; fi
MOCK
cat >cosign <<'MOCK'
#!/usr/bin/env bash
echo "$*" >> calls
if [[ $1 == verify && -n $VERIFY_ERROR ]]; then
  attempt=$(grep -c '^verify ' calls)
  if (( attempt <= VERIFY_FAILURES )); then
    echo "$VERIFY_ERROR" >&2
    exit "${VERIFY_STATUS:-10}"
  fi
fi
exit "${SIGN_STATUS:-0}"
MOCK
cat >./sleep <<'MOCK'
#!/usr/bin/env bash
echo "sleep $1" >> calls
MOCK
chmod +x gh skopeo cosign sleep
for tool in gh skopeo cosign sleep; do [[ $(command -v "$tool") == "$work/$tool" ]]; done
reject() {
  if "$@" >/dev/null 2>&1; then echo "Unexpected success: $*" >&2; exit 1; fi
}
absent() { reject grep -F "$1" calls; }

sha=0123456789012345678901234567890123456789
printf '56\t%s\treleaser-pleaser--branches--main\t%s\tchore(main): release v3.10.0\n' \
  "$GITHUB_REPOSITORY" "$sha" >pending
scripts/release/tag.sh
grep -qx tagged=true "$GITHUB_OUTPUT"
grep -qF "ref=refs/tags/v3.10.0 -f sha=$sha" calls
grep -qF 'pr edit 56' calls
: >calls
EXISTING=$sha scripts/release/tag.sh
absent '/git/refs '
reject env EXISTING=other scripts/release/tag.sh
sed -i 's/contentways/other/' pending
reject scripts/release/tag.sh

scripts/release/github.sh
grep -qF 'release create v3.10.0 --verify-tag --draft' calls
grep -qF 'release edit v3.10.0 --draft=false --latest' calls
: >calls
DRAFT=false scripts/release/github.sh
absent 'release upload'
absent 'release edit'
reject env DRAFT=true SIGN_STATUS=1 scripts/release/github.sh
reject env DRAFT=true CORRUPT=1 scripts/release/github.sh
absent 'release edit'

: >calls
reject env REMOTE=denied scripts/release/publish-image.sh registry/test
reject env REMOTE=conflict scripts/release/publish-image.sh registry/test
absent 'copy --all'
REMOTE=missing scripts/release/publish-image.sh registry/test
grep -qF 'docker://registry/test:3.10.0' calls
grep -qF 'docker://registry/test:latest' calls
grep -qF 'sign --yes registry/test@sha256:' calls
: >calls
for tag in v3.9.0 v4.0.0-rc.0; do
  GITHUB_REF_NAME=$tag scripts/release/publish-image.sh registry/test
done
reject env SIGN_STATUS=1 scripts/release/publish-image.sh registry/test
absent ':latest'

# Only an absent signature gets a bounded retry. Never sign twice or promote
# latest after a failed verification.
: >calls
export VERIFY_ERROR='Error: no signatures found' VERIFY_FAILURES=2
scripts/release/publish-image.sh registry/test
[[ $(grep -c '^sign ' calls) == 1 && $(grep -c '^verify ' calls) == 3 ]]
[[ $(grep '^verify ' calls | sort -u | wc -l) == 1 ]]
grep -qF 'docker://registry/test:latest' calls
: >calls
reject env VERIFY_FAILURES=10 scripts/release/publish-image.sh registry/test
[[ $(grep -c '^verify ' calls) == 6 ]]
diff -u <(printf 'sleep %s\n' 2 4 8 16 32) <(grep '^sleep ' calls)
absent ':latest'
: >calls
reject env VERIFY_ERROR='Error: certificate identity mismatch' scripts/release/publish-image.sh registry/test
reject env VERIFY_STATUS=1 scripts/release/publish-image.sh registry/test
absent 'sleep '
absent ':latest'

# Require the payload to match the platform, even when the OCI annotation
# alone points to the right manifest.
statement='{"predicateType":"spdx","predicate":{"id":"test"},"subject":[{"name":"cli","digest":{"sha256":"abc"}}]}'
subject() {
  jq "$1" <<< "$statement" |
    jq -e --arg type spdx --arg digest abc -f scripts/release/subject.jq >/dev/null
}
subject '.'
reject subject '.subject = []'
reject subject '.subject[0].digest.sha256 = "wrong"'
reject subject '.subject += [{"name":"other","digest":{"sha256":"wrong"}}]'
reject subject '.predicateType = "other"'
reject subject 'del(.predicate)'

# A missing report must fail closed. Only actionable high and critical issues
# block publication. SARIF generation uses the unfiltered Trivy input.
policy() {
  jq -en --arg level "$1" --arg fix "$2" \
    '{Results:[{Vulnerabilities:[{Severity:$level,FixedVersion:$fix}]}]}' |
    jq -e -f scripts/release/policy.jq >/dev/null
}
for level in CRITICAL HIGH; do
  reject policy "$level" 1.26.12
  policy "$level" ''
done
for level in MEDIUM LOW UNKNOWN; do policy "$level" 1.26.12; done
reject jq -en -f scripts/release/policy.jq
echo 'Release tests passed'
