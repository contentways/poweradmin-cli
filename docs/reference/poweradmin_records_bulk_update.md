## poweradmin records bulk update

Submit a bulk update document

```
poweradmin records bulk update [flags]
```

### Examples

```
  poweradmin records bulk update --zone-name example.com --file records.yaml --dry-run
```

### Options

```
      --dry-run            Preview on a server with verified dry-run support
  -f, --file string        YAML or JSON document, or - for stdin
  -h, --help               help for update
  -o, --output string      Output format. One of: table|full|json|yaml (default "table")
  -q, --quiet              Suppress successful write output, keeping previews and diagnostics
      --reason string      Change log reason for the entire batch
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

* [poweradmin records bulk](poweradmin_records_bulk.md)	 - Manage records in one batch

