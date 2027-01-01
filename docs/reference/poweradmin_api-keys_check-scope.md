## poweradmin api-keys check-scope

Evaluate record restrictions locally, without authorizing or writing

```
poweradmin api-keys check-scope [flags]
```

### Options

```
      --acme-only              Also simulate an ACME-only deployment policy
      --current-count int      Existing RRSet size for replace (unknown requires delete) (default -1)
      --distinct-count int     Distinct proposed values for replace (default -1)
  -h, --help                   help for check-scope
      --id int                 Resource ID
      --name string            Absolute record owner
      --no-header              Suppress table headers
      --operation string       Record operation: view|create|update|delete|replace
  -o, --output string          Output format: table|json|yaml (default "table")
      --record-names strings   Additional absolute owner restrictions to simulate
      --record-types strings   Additional record types to simulate
      --type string            Record type
      --zone-id int            Zone ID
      --zone-name string       Zone name
```

### Options inherited from parent commands

```
  -k, --api-key string   Poweradmin API key (overrides config and env)
  -u, --url string       Poweradmin URL (e.g. https://dns.example.com)
  -v, --verbose          Log HTTP requests/responses to stderr for debugging
```

### SEE ALSO

* [poweradmin api-keys](poweradmin_api-keys.md)	 - Manage API keys and their permission templates over HTTPS

