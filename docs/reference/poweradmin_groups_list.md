## poweradmin groups list

List all groups

### Synopsis

List all groups in Poweradmin.

```
poweradmin groups list [flags]
```

### Options

```
  -h, --help            help for list
      --no-header       Suppress table header row
      --order string    Sort direction for --sort: asc|desc (default "asc")
  -o, --output string   Output format. One of: table|json|yaml (default "table")
      --page int        Return one page, numbered from 1 (omit both paging flags for all results)
      --per-page int    Return one page with this many items (1-10000) (default 100)
      --query string    Case-insensitive server-side substring search
      --sort string     Sort by field. One of: id|name|member_count|zone_count|created_at
```

### Options inherited from parent commands

```
  -k, --api-key string   Poweradmin API key (overrides config and env)
  -u, --url string       Poweradmin URL (e.g. https://dns.example.com)
  -v, --verbose          Log HTTP requests/responses to stderr for debugging
```

### SEE ALSO

* [poweradmin groups](poweradmin_groups.md)	 - Manage Poweradmin groups

