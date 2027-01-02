#!/usr/bin/env bash
# Exercise the release entry point without contacting either repository.
set -euo pipefail

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export PATH="$work:$PATH" FIXTURE="$work" GH_TOKEN=cli-reader HOMEBREW_TAP_TOKEN=tap-writer
export GITHUB_REPOSITORY=contentways/poweradmin-cli GITHUB_REF_NAME=v3.10.0
export PARENT=0123456789012345678901234567890123456789

cat >"$work/gh" <<'MOCK'
#!/usr/bin/env bash
set -euo pipefail
case "$*" in
  'api --paginate repos/contentways/poweradmin-cli/tags?'*)
    [[ $GH_TOKEN == cli-reader ]]
    printf '%s\n' v3.9.0 v3.10.0 v4.0.0-rc.0 ;;
  'release download v3.10.0 -R contentways/poweradmin-cli -p checksums.txt')
    [[ $GH_TOKEN == cli-reader ]]
    cp "$FIXTURE/manifest" checksums.txt ;;
  'api graphql -f query='*)
    [[ $GH_TOKEN == tap-writer ]]
    jq -n --arg oid "$PARENT" --rawfile text "$FIXTURE/formula" '{oid:$oid,file:{object:{text:$text}}}' ;;
  'api graphql -f head='*)
    [[ $GH_TOKEN == tap-writer && $4 == "head=$PARENT" && $8 == "title=poweradmin-cli 3.10.0" ]]
    [[ $* == *'expectedHeadOid: $head'* && $* == *'path: "Formula/poweradmin-cli.rb"'* ]]
    [[ ${CONFLICT:-} != yes ]] || exit 1
    echo "${6#contents=}" | base64 -d > "$FIXTURE/written"
    echo "https://github.com/contentways/homebrew-tap/commit/abc123" ;;
  *) exit 2 ;;
esac
MOCK
chmod +x "$work/gh"
[[ $(command -v gh) == "$work/gh" ]]

# The updater must preserve unrelated lines and map hashes by filename.
base=https://github.com/contentways/poweradmin-cli/releases/download
formula() {
  local tag=$1 os cpu name
  echo 'class PoweradminCli < Formula'
  for os in Darwin Linux; do
    if [[ $os == Darwin ]]; then echo '  on_macos do'; else echo '  on_linux do'; fi
    for cpu in arm64 x86_64; do
      if [[ $cpu == arm64 ]]; then echo '    on_arm do'; else echo '    on_intel do'; fi
      name=poweradmin-cli_${os}_$cpu.tar.gz
      echo "      url \"$base/$tag/$name\""
      echo "      sha256 \"$(echo "$tag/$name" | sha256sum | cut -d' ' -f1)\""
      echo '    end'
    done
    echo '  end'
  done
  echo 'end'
}
formula v3.9.0 > "$work/formula"
formula v3.10.0 > "$work/expected"
for name in poweradmin-cli_{Linux,Darwin}_{x86_64,arm64}.tar.gz; do
  echo "$(echo "v3.10.0/$name" | sha256sum | cut -d' ' -f1)  $name"
done > "$work/manifest"
export MANIFEST_SHA256
MANIFEST_SHA256=$(sha256sum "$work/manifest" | cut -d' ' -f1)
update=scripts/release/homebrew.sh
reject() {
  if "$@" >/dev/null 2>&1; then echo "Unexpected success" >&2; exit 1; fi
  [[ ! -e $work/written ]]
}

"$update"
cmp "$work/expected" "$work/written"
mv "$work/written" "$work/formula"
"$update"
formula v3.11.0 > "$work/formula"
"$update"
formula v3.9.0 > "$work/formula"
GITHUB_REF_NAME=v3.9.0 "$update"
GITHUB_REF_NAME=v4.0.0-rc.0 "$update"
[[ ! -e $work/written ]]
reject env CONFLICT=yes "$update"
reject env HOMEBREW_TAP_TOKEN= "$update"
reject env MANIFEST_SHA256="$(printf '%064d' 0)" "$update"
sed 's/v3.9.0/v3.10.0/g' "$work/formula" > "$work/changed"
mv "$work/changed" "$work/formula"
reject "$update"
formula v3.9.0 > "$work/formula"
sed -i 's/Darwin_arm64/Linux_arm64/' "$work/formula"
reject "$update"
formula v3.9.0 > "$work/formula"
cp "$work/manifest" "$work/good"
head -1 "$work/good" >> "$work/manifest"
MANIFEST_SHA256=$(sha256sum "$work/manifest" | cut -d' ' -f1)
reject "$update"
sed '1s/^./x/' "$work/good" > "$work/manifest"
MANIFEST_SHA256=$(sha256sum "$work/manifest" | cut -d' ' -f1)
reject "$update"
sed '1d' "$work/good" > "$work/manifest"
MANIFEST_SHA256=$(sha256sum "$work/manifest" | cut -d' ' -f1)
reject "$update"
echo 'Homebrew release tests passed'
