## poweradmin rrsets delete

Delete an entire record set

```
poweradmin rrsets delete [flags]
```

### Options

```
      --dry-run            Show the deletion target without writing
  -h, --help               help for delete
      --if-match string    Require the quoted ETag from rrsets get
      --name string        Record owner
  -o, --output string      Output format. One of: table|full|json|yaml (default "table")
  -q, --quiet              Suppress successful write output, keeping previews and diagnostics
      --type string        Record type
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

