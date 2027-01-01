## poweradmin api-keys templates update

Edit an API key template

```
poweradmin api-keys templates update [flags]
```

### Options

```
      --clear-permissions     Explicitly remove every permission
      --description string    Template description
  -h, --help                  help for update
      --id int                Resource ID
      --name string           Template name
      --no-header             Suppress table headers
  -o, --output string         Output format: table|json|yaml (default "table")
      --permissions strings   Permission IDs to assign, replacing any existing grants
  -y, --yes                   Approve this change
```

### Options inherited from parent commands

```
  -k, --api-key string   Poweradmin API key (overrides config and env)
  -u, --url string       Poweradmin URL (e.g. https://dns.example.com)
  -v, --verbose          Log HTTP requests/responses to stderr for debugging
```

### SEE ALSO

* [poweradmin api-keys templates](poweradmin_api-keys_templates.md)	 - Manage dedicated API key permission templates

