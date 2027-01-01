# API keys (CLI v3.8.0)

Use a trusted HTTPS endpoint with support for [API key management](https://github.com/poweradmin/poweradmin/pull/2091)
and [dedicated templates](https://github.com/poweradmin/poweradmin/pull/2090).
Those features depend on the corresponding Poweradmin server changes and
database migrations. The CLI uses your existing configuration for the
calling credential. Key management requires HTTPS even for local servers.
No command follows redirects or retries a key mutation at the SDK level.

Supply positive decimal IDs without leading zeroes, including in comma-separated
lists. For example, use `10` instead of `010`. In structured output an
unrestricted operation list appears as `null` in both JSON and YAML. An empty
array is distinct and grants no operations.

## Issue a restricted key

Review the target zone ID and use a private directory outside the repository.
The following example assumes a POSIX shell and a caller authorized to
provision a key for zone 42.

```bash
poweradmin zones get --id 42
keydir=$(mktemp -d) || exit 1
poweradmin api-keys create --name zone-reader --read-only \
  --operations view --zone-ids 42 --secret-file "$keydir/reader.key" --yes
```

The server returns the secret only once. The CLI reserves a new file
before requesting the key and writes the credential without a trailing
newline. Existing paths, including symbolic links, are rejected.
On Unix the requested file mode is 0600. On Windows choose a directory
with a private ACL. Move the secret into your credential store and remove
the temporary file when it is no longer needed. Treat backups as sensitive.

Only metadata appears in table, JSON or YAML output. SDK request tracing
is suppressed for this command group. After an uncertain creation, inspect
`api-keys list` before retrying. Revoke a key if you cannot recover its file.

## Inspect, narrow and revoke

```bash
poweradmin api-keys list -o json
poweradmin api-keys get --id 7 -o yaml
poweradmin api-keys update --id 7 --name production-reader --yes
poweradmin api-keys disable --id 7 --yes
poweradmin api-keys revoke --id 7 --yes
```

Use IDs returned by your server. Every mutation requires `--yes`. Disabling
is irreversible through the API. Revocation deletes the key permanently.
Use another administrative credential to manage the key you normally use.

Omitted restrictions inherit the calling key's limits on creation and stay
unchanged on update. For an unrestricted caller, omitting restrictions
can create an unrestricted credential. Use `--owner-id` only at creation,
`--template-id` for the permission ceiling and `--expires-at` for a future
RFC3339 timestamp in whole seconds, such as `2030-01-01T00:00:00Z`.
The explicit options `--all-zones`, `--all-operations`, `--no-expiry` and
`--no-template` request removal of a restriction. The server rejects
scope expansion and enforces the caller's permission ceiling.

## Check record scope

```bash
poweradmin api-keys check-scope --id 7 --operation view \
  --zone-id 42 --zone-name example.org --name www.example.org --type A -o json
```

The command fetches the key metadata and evaluates the supplied zone
and absolute owner locally. Verify that the zone ID and name belong
together. A successful evaluation exits with zero for either result.
Inspect `scope_matches` in scripts. An inactive key never matches.
A match does not establish server authorization. Owner permissions,
template grants and server policy can still deny the operation.

Use `view`, `create`, `update`, `delete` or `replace`. For an RRSet
replacement, provide `--current-count` and `--distinct-count` after DNS
normalization. A shrinking set or unknown count requires delete permission.
The optional `--acme-only`, `--record-names` and `--record-types` flags
simulate additional deployment restrictions for this check only.
They are not stored on the key.

## Dedicated permission templates

Review the permission IDs for your installation before creating a template.
The example uses permission 43 for reading owned zones.

```bash
poweradmin api-keys templates list --query reader
poweradmin api-keys templates create --name reader --description "View owned zones" --permissions 43 --yes
poweradmin api-keys templates get --name reader
poweradmin api-keys templates update --id 9 --description "Zone readers" --yes
poweradmin api-keys templates delete --id 9 --yes
```

The generic `permission-templates` commands only modify user and group
templates. Use `api-keys templates` for every API key template mutation.
A mixed interactive deletion is refused before any template is deleted.
Partial updates merge against one fresh read. Coordinate concurrent edits
because the server does not support conditional writes for templates.

The list is restricted to `api_key` templates. Use `get` to see the grants.
On update, `--permissions` replaces the ID list, omission preserves the
grants and `--clear-permissions` explicitly clears them. A template
limits owner permissions. It cannot grant additional rights. Assigned
templates cannot be deleted.
