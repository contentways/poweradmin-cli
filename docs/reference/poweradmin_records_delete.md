## poweradmin records delete

Delete a DNS record

### Synopsis

Delete a DNS record by ID from a zone.

```
poweradmin records delete [flags]
```

### Options

```
      --dry-run            Show what would be deleted without making changes
  -h, --help               help for delete
      --id string          Record ID (opaque string returned by the API)
      --if-match string    Require the quoted RRSet ETag from rrsets get
  -i, --interactive        Interactively select records to delete (feature preview)
  -o, --output string      Output format. One of: table|json|yaml (default "table")
  -q, --quiet              Suppress output after deletion
  -y, --yes                Skip confirmation prompt
      --zone-id string     Zone ID
      --zone-name string   Zone name (e.g. example.com)
```

### Options inherited from parent commands

```
  -k, --api-key string   Poweradmin API key (overrides config and env)
  -u, --url string       Poweradmin URL (e.g. https://dns.example.com)
  -v, --verbose          Log HTTP requests/responses to stderr for debugging
```

### SEE ALSO

* [poweradmin records](poweradmin_records.md)	 - Manage DNS records

