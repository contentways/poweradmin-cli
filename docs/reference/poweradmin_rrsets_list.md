## poweradmin rrsets list

List record sets

```
poweradmin rrsets list [flags]
```

### Options

```
      --content-filter string   Filter by record content substring
  -h, --help                    help for list
      --name-filter string      Filter by owner substring
      --no-header               Suppress table header row
      --order string            Sort direction for --sort: asc|desc (default "asc")
  -o, --output string           Output format. One of: table|full|json|yaml (default "table")
      --page int                Return one page, numbered from 1 (omit both paging flags for all results)
      --per-page int            Return one page with this many items (1-10000) (default 100)
      --query string            Case-insensitive server-side substring search
      --sort string             Sort by field. One of: name|type|ttl
      --type string             Filter by record type
      --zone-id string          Zone ID
      --zone-name string        Zone name
```

### Options inherited from parent commands

```
  -k, --api-key string   Poweradmin API key (overrides config and env)
  -u, --url string       Poweradmin URL (e.g. https://dns.example.com)
  -v, --verbose          Log HTTP requests/responses to stderr for debugging
```

### SEE ALSO

* [poweradmin rrsets](poweradmin_rrsets.md)	 - Manage DNS record sets

