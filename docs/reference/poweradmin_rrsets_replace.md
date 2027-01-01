## poweradmin rrsets replace

Create or replace an entire record set

### Synopsis

Replace all values for one name and type. An etag in the file automatically enables If-Match. Use an unversioned copy for previews.

```
poweradmin rrsets replace [flags]
```

### Examples

```
  poweradmin rrsets replace --zone-name example.com --file rrset.yaml --yes
```

### Options

```
      --dry-run            Preview on a server with verified dry-run support
  -f, --file string        YAML or JSON document, or - for stdin
  -h, --help               help for replace
      --if-match string    Require the quoted ETag from rrsets get
      --no-header          Suppress table header row
  -o, --output string      Output format. One of: table|full|json|yaml (default "table")
  -q, --quiet              Suppress successful write output, keeping previews and diagnostics
  -y, --yes                Approve the write
      --zone-id string     Zone ID
      --zone-name string   Zone name
```

### Options inherited from parent commands

```
  -k, --api-key string   Poweradmin API key (overrides config and env)
  -u, --url string       Poweradmin URL (e.g. https://dns.example.com)
  -v, --verbose          Log HTTP requests/responses to stderr for debugging
```

### SEE ALSO

* [poweradmin rrsets](poweradmin_rrsets.md)	 - Manage DNS record sets

