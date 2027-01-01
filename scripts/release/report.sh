#!/usr/bin/env bash
# Generate the full report before enforcing the release policy.
set -euo pipefail

report=$1
trivy convert --format sarif --output "${report%.json}.sarif" "$report"
jq -r '.Results[].Vulnerabilities[]? |
  [.Severity, .VulnerabilityID, .PkgName, .InstalledVersion, (.FixedVersion // "unfixed")] | @tsv' "$report"
if ! jq -e -f scripts/release/policy.jq "$report" >/dev/null; then
  echo "Release policy failed for $report. Check the report for fixable HIGH or CRITICAL findings." >&2
  exit 1
fi
