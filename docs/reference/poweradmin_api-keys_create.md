## poweradmin api-keys create

Issue a key and save its secret in a new private file

```
poweradmin api-keys create [flags]
```

### Examples

```
  poweradmin api-keys create --name reader --read-only --zone-ids 42 --secret-file ./reader.key --yes
```

### Options

```
      --all-operations       Explicitly request unrestricted operations
      --all-zones            Explicitly request unrestricted zones
      --expires-at string    Expiry including timezone (RFC3339, whole seconds)
  -h, --help                 help for create
      --name string          Key name
      --no-expiry            Explicitly request no expiration
      --no-header            Suppress table headers
      --no-template          Explicitly request no template
      --operations strings   Allowed operations: view,create,update,delete
  -o, --output string        Output format: table|json|yaml (default "table")
      --owner-id int         Owner user ID (administrator only)
      --read-only            Limit the key to read access
      --secret-file string   New file for the one-time credential (required)
      --template-id int      Dedicated API key permission template ID
  -y, --yes                  Approve this change
      --zone-ids strings     Allowed zone IDs (comma-separated)
```

### Options inherited from parent commands

```
  -k, --api-key string   Poweradmin API key (overrides config and env)
  -u, --url string       Poweradmin URL (e.g. https://dns.example.com)
  -v, --verbose          Log HTTP requests/responses to stderr for debugging
```

### SEE ALSO

* [poweradmin api-keys](poweradmin_api-keys.md)	 - Manage API keys and their permission templates over HTTPS

