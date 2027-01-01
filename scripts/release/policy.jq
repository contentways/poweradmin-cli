# Keep the original report intact, including unfixed and lower severity findings.
if (.Results | type) != "array" or (.Results | length) == 0 then
  error("Empty Trivy report")
else
  [.Results[].Vulnerabilities[]? |
    select((.Severity == "HIGH" or .Severity == "CRITICAL") and
           ((.FixedVersion // "") | length > 0))] | length == 0
end
