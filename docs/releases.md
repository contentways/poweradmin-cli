# CLI releases

This process applies to tags created after v3.8.0 with the new workflow.
Older tags retain their original workflows and assets.

## Verify a download

Set `tag` to the version you downloaded. From the directory containing the
archive, download its checksum manifest and Cosign bundle. Use a fresh
directory containing only files from this release.

```bash
repo=contentways/poweradmin-cli
gh release download "$tag" -R "$repo" -p checksums.txt -p checksums.sigstore.json
cosign verify-blob --bundle checksums.sigstore.json \
  --certificate-identity "https://github.com/$repo/.github/workflows/release.yml@refs/tags/$tag" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com checksums.txt
sha256sum --check --ignore-missing checksums.txt
gh attestation verify poweradmin-cli_Linux_x86_64.tar.gz -R "$repo"
```

Replace the archive name in the last command for other platforms. Check that
your archive appears in the checksum output. The signed manifest covers all six
archives and the Trivy-generated `sbom.spdx.json`.

## Release a version

1. Review the generated release PR and its changelog. Merge after CI succeeds.
2. The main workflow uses `RELEASER_PLEASER_TOKEN` to tag the merge commit and
   mark the PR as tagged. The token must be able to trigger the tag workflow.
3. The tag workflow verifies the source is on main, tests the CLI and builds
   the archives once. It downloads the draft assets and verifies their checksums
   and signature before publishing on GitHub.
4. In parallel, BuildKit packages both Linux binaries with SPDX and provenance
   attestations. Before upload, the build checks that each platform has an
   SPDX and a SLSA statement with a subject matching its manifest digest.
   Both registries share the same index and Docker Hub package name in the
   statements. Docker Hub and GHCR publish independently and sign
   the OCI index by digest. Only the highest stable tag can update `latest`.

Docker Hub uses `DOCKER_USERNAME` and `DOCKER_PASSWORD` (an access token).
GHCR uses the job token with package write access. For the first publication,
check package access and visibility for `ghcr.io/contentways/poweradmin-cli`.
A public repository alone does not guarantee anonymous access to the package.

## Homebrew

The Homebrew job runs after GitHub publishes a stable release. It updates
`Formula/poweradmin-cli.rb` in [contentways/homebrew-tap](https://github.com/contentways/homebrew-tap)
independently of the container registries. It checks the downloaded manifest
against the digest from the verified GitHub job and replaces only the four
macOS and Linux archive URLs and SHA-256 values.

Set the Actions secret `HOMEBREW_TAP_TOKEN` in `contentways/poweradmin-cli`.
Use a fine-grained personal access token owned by an authorized maintainer
with access to just `contentways/homebrew-tap` and **Contents: Read and write**.
The token owner must be able to commit directly to the tap's `main` branch.
GitHub signs the commit through `createCommitOnBranch` under that account.

Pre-releases, superseded tags and identical formulas are skipped. A changed
checksum for an existing version requires investigation. If the tap advances
during the update, the write fails safely. Review the tap changes and re-run
the failed job. A missing or expired token also requires only a Homebrew job
retry after the secret is configured.

## Security checks

CI and release builds run `govulncheck` on the source. Trivy inspects the final
six binaries before either publication path starts. The image job inspects
AMD64 and ARM64 separately before either registry receives the image.
Reports retain all severities, including findings without a fix. A HIGH or
CRITICAL finding with a fixed version blocks the affected publication path.
A missing platform or failed scan also stops publication.

The weekly workflow checks the Go patch level and runs `govulncheck` again.
It downloads the actual Docker Hub `latest` index, which includes both
architectures, so newly disclosed vulnerabilities are visible without a rebuild.
The release and weekly image scans upload separate per-architecture SARIF
reports to GitHub code scanning. PR builds keep reports as workflow artifacts
without requesting security write access. Dependabot checks Go modules, the
Docker base image and GitHub Actions weekly.

Run `scripts/release/test.sh` to exercise the policy and publication logic
offline. Run `scripts/release/check-go.sh` to compare the version in `go.mod`
with the latest supported patch in the same Go series.

## Recover a failed job

After signing, the registry job verifies the signature against the exact
digest and workflow identity. If Cosign reports that no signature is visible
yet, the job waits 2, 4, 8, 16 and 32 seconds between checks. It signs once
per attempt and only promotes `latest` after verification succeeds.
Other verification errors stop publication immediately.

Check the Release run summary for each destination. After correcting the cause,
use **Re-run failed jobs** while the original artifacts are available. This
reuses the scanned archive and avoids generating a different image digest.
A retry can complete a draft or sign an identical image. It refuses to replace
published GitHub assets or a versioned image with a different digest.

For a new manual run, select the existing tag as the workflow ref and enter
the same tag in the input. Use this only when rebuilding is appropriate.
A fresh build can produce different SBOM metadata or digests. If the published
files differ, investigate and release a new version instead of moving a tag.
