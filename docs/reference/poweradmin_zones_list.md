## poweradmin zones list

List all DNS zones

### Synopsis

List all DNS zones in Poweradmin.

```
poweradmin zones list [flags]
```

### Options

```
  -h, --help                 help for list
      --name-filter string   Filter by zone name (substring match)
      --no-header            Suppress table header row
      --order string         Sort direction for --sort: asc|desc (default "asc")
  -o, --output string        Output format. One of: table|json|yaml|full (default "table")
      --page int             Return one page, numbered from 1 (omit both paging flags for all results)
      --per-page int         Return one page with this many items (1-10000) (default 100)
      --query string         Case-insensitive server-side substring search
      --sort string          Sort by field. One of: id|name|type
      --type string          Filter by zone type. One of: NATIVE|MASTER|SLAVE
```

### Options inherited from parent commands

```
  -k, --api-key string   Poweradmin API key (overrides config and env)
  -u, --url string       Poweradmin URL (e.g. https://dns.example.com)
  -v, --verbose          Log HTTP requests/responses to stderr for debugging
```

### SEE ALSO

* [poweradmin zones](poweradmin_zones.md)	 - Manage DNS zones

