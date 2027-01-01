## poweradmin zones create

Create a DNS zone

### Synopsis

Create a new DNS zone in Poweradmin.

DNSSEC signing runs during creation, before any --nameserver records are added.
Use a template with NS records if signing requires them. A signing warning
leaves the zone in place. Check its DNSSEC status before publishing DS records.

```
poweradmin zones create [name] [flags]
```

### Options

```
      --enable-dnssec        Request DNSSEC signing during zone creation
  -h, --help                 help for create
  -i, --interactive          Prompt interactively for missing values (feature preview)
      --nameserver strings   Nameserver to add (comma-separated or multiple flags)
  -o, --output string        Output format. One of: table|json|yaml (default "table")
  -q, --quiet                Only print the ID of the created zone
      --template-id int      Zone template ID to apply during creation
      --ttl int              TTL for the created NS records (default 3600)
      --type string          Zone type. One of: NATIVE|MASTER|SLAVE (default "NATIVE")
```

### Options inherited from parent commands

```
  -k, --api-key string   Poweradmin API key (overrides config and env)
  -u, --url string       Poweradmin URL (e.g. https://dns.example.com)
  -v, --verbose          Log HTTP requests/responses to stderr for debugging
```

### SEE ALSO

* [poweradmin zones](poweradmin_zones.md)	 - Manage DNS zones

