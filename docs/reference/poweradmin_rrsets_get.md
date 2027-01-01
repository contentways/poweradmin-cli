## poweradmin rrsets get

Read one record set and its version when available

```
poweradmin rrsets get [flags]
```

### Examples

```
  poweradmin rrsets get --zone-name example.com --name www --type A -o yaml
```

### Options

```
  -h, --help               help for get
      --name string        Record owner
      --no-header          Suppress table header row
  -o, --output string      Output format. One of: table|full|json|yaml (default "table")
      --type string        Record type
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

