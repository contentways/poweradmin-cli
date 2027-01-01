## poweradmin records create

Create a DNS record

### Synopsis

Create a new DNS record in a zone.

```
poweradmin records create [flags]
```

### Options

```
      --comment string     Store a record comment (shared by the RRSet on API backends)
      --content string     Record content (e.g. 1.2.3.4 for A records)
      --create-ptr         Create a matching PTR for an A or AAAA record
  -h, --help               help for create
      --if-match string    Require the quoted RRSet ETag from rrsets get
  -i, --interactive        Prompt interactively for missing values (feature preview)
      --name string        Record name (e.g. www.example.com)
  -o, --output string      Output format. One of: table|json|yaml (default "table")
      --priority int       Record priority, used for MX records (default: 0)
  -q, --quiet              Only print the ID of the created record
      --ttl int            Time to live in seconds (default: 3600) (default 3600)
      --type string        Record type. One of: A|AAAA|CNAME|MX|TXT|NS|SRV|...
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

