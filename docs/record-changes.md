# Bulk changes and record sets (unreleased)

## Server support

Use server previews only after verifying that **every** backend supports
the requested preview. Bulk and RRSet previews are separate features.
The SDK probes the selected endpoint with an incomplete request before
sending the change document. A mixed-version cluster could route the real
request to an older server that ignores `dry_run` and applies changes.
A preview also skips some write-time checks. If a response is ambiguous,
read back the affected records before retrying.

[RRSet previews](https://github.com/poweradmin/poweradmin/pull/2075) and
[conditional writes](https://github.com/poweradmin/poweradmin/pull/2076)
require corresponding server support. The CLI never retries a failed
preview or conditional request as an unconditional write.

## Input and output

Use a single YAML or JSON mapping up to 8 MiB. Use decimal integers for
TTL and priority and booleans for disabled and create_ptr. Quote text that
looks like a number, boolean or date. Null entries, aliases, duplicate and
unknown keys, empty identifiers and fractional values are rejected before
submission. Only a record comment may be explicitly cleared with `""`.

Use `-o full` for untruncated tables. With `--quiet`, successful writes
produce no stdout. Previews, warnings and failure reports remain visible.

## Bulk operations

Supply the document with `--file PATH` or
`--file -` for stdin. Select one zone by `--zone-id` or `--zone-name`.
For example, save this as `records.yaml` and replace the example IDs
with IDs from `records list -o json`.

```yaml
operations:
  - action: create
    name: www.example.com
    type: A
    content: 192.0.2.1
    ttl: 300
    comment: Web frontend
    create_ptr: true
  - action: update
    id: "123"
    disabled: false
    comment: ""
  - action: delete
    id: "124"
```

```bash
poweradmin records bulk apply --zone-name example.com --file records.yaml --reason "Move frontend" --dry-run
# After reviewing the preview
poweradmin records bulk apply --zone-name example.com --file records.yaml --reason "Move frontend" --yes
```

For a single action use `records bulk create`, `update` or `delete` with the
same document structure. Omit `action` or match the selected command.
Updates send only supplied fields. Use `comment: ""` to clear the stored
comment. On API backends comments may be shared across the RRSet.
`--reason` is the audit comment for the batch. `create_ptr` applies only
to A and AAAA creation. Check stderr or the structured `warnings` field
for PTR failures. Older servers may ignore optional fields silently.
Bulk operations have no `--if-match` support. The server defaults to
1,000 operations per batch and administrators can change that limit.

A failed batch exits with a nonzero status. If the server supplies a report,
`-o json` and `-o yaml` include `success: false`, the server counters, errors
and warnings on stdout. Diagnostics also appear on stderr. SQL backends
can roll back earlier changes. On API backends earlier writes may persist.
Read back the zone before retrying or resubmitting individual operations.
Do not interpret a missing report as proof that no writes succeeded.

## Record sets

Replacement overwrites **all** records for one name and type. Include every
value you want to keep. Use `@` for the zone apex and ASCII or punycode
for owner names. Save this example as `rrset.yaml`.

```yaml
name: www
type: A
ttl: 300
records:
  - content: 192.0.2.1
  - content: 192.0.2.2
    disabled: false
```

Each entry may also set `priority`. Omitted priority and disabled values
default to zero and false. To create or replace without a version check,
use `--yes` in place of `--dry-run`.

```bash
poweradmin rrsets replace --zone-name example.com --file rrset.yaml --dry-run
poweradmin rrsets delete --zone-name example.com --name www --type A --dry-run
```

Replacement previews show added, removed and unchanged values. Deletion
previews only print the target. Use `rrsets get` to review its contents.
Deletion requires `--yes` and removes the entire set.

## Edit an exported RRSet

```bash
poweradmin rrsets get --zone-name example.com --name www --type A -o yaml > www.yaml
# Review and edit the records in www.yaml
poweradmin rrsets replace --zone-name example.com --file www.yaml --yes
```

JSON works the same way. On versioned servers, keep the exported `etag`
unchanged. It automatically enables If-Match. A different flag value,
including `*`, is rejected. For previews use a separate copy without the
tag. On servers without ETags the export is unversioned and replacement
is unconditional. Dotted names can require zone read access to verify
the relative owner. Use a relative owner or `@` when appropriate.

## Conditional writes

Read the current version **before** editing. Keep the quotes inside the
ETag. This example uses `jq` and stops if the server provides no version.

```bash
etag=$(poweradmin rrsets get --zone-name example.com --name www --type A -o json | jq -er '.etag') || exit 1
# Review the current set and prepare rrset.yaml before applying it.
poweradmin rrsets replace --zone-name example.com --file rrset.yaml --if-match "$etag" --yes
```

The same flag works with `rrsets delete` and single `records create`,
`update` and `delete` operations on an existing set. A literal `'*'`
checks existence only. Conditional writes require a readable version and
cannot create an absent set. On a conflict, read the current set and
reconcile changes. Run previews separately from conditional writes.
