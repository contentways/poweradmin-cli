## poweradmin records update

Update a DNS record

### Synopsis

Update an existing DNS record in a zone.

```
poweradmin records update [flags]
```

### Options

```
      --comment string     Set the record comment (shared by the RRSet on API backends). Use --comment='' to clear it
      --content string     New record content
      --disabled           Disable the record
  -h, --help               help for update
      --id string          Record ID (required)
      --if-match string    Require the quoted RRSet ETag from rrsets get
      --name string        New record name
  -o, --output string      Output format. One of: table|json|yaml (default "table")
      --priority int       New priority (for MX records)
      --ttl int            New TTL in seconds
      --type string        New record type. One of: A|AAAA|CNAME|MX|TXT|NS|SRV|...
      --update-ptr         Update the matching PTR for an A or AAAA record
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

