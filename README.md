# poweradmin-cli

[![CI](https://github.com/contentways/poweradmin-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/contentways/poweradmin-cli/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/contentways/poweradmin-cli/branch/main/graph/badge.svg)](https://codecov.io/gh/contentways/poweradmin-cli)

A command-line interface for managing DNS zones, records, users and groups via the [Poweradmin](https://www.poweradmin.org) REST API.

CLI v3.8.0 uses [poweradmin-go v5.1.0](https://github.com/contentways/poweradmin-go/releases/tag/v5.1.0).

## Requirements

- Poweradmin 4.3.0+ running in API-mode (`PA_DNS_BACKEND=api`)
- A valid Poweradmin API key

## Upgrading from v3.7.0

Keep your existing configuration and API key. Check `poweradmin version`
after upgrading. The examples marked v3.8.0 require the new binary.

Check the [SDK server matrix](https://github.com/contentways/poweradmin-go/blob/v5.1.0/docs/compatibility.md#feature-availability)
before enabling new functionality. The CLI version alone cannot establish
server support. Poweradmin 4.5.1 can ignore stored record comments and
bulk PTR requests. Verify preview support on every replica before using
[bulk or RRSet previews](docs/record-changes.md#server-support).

## Installation

### Homebrew

Install from the [Contentways tap](https://github.com/contentways/homebrew-tap)
on macOS or Linux (ARM64 and x86_64).

```bash
brew install contentways/tap/poweradmin-cli
poweradmin version
```

To upgrade, run `brew update` followed by `brew upgrade contentways/tap/poweradmin-cli`.

### From release

Download the latest binary for your platform from the [releases page](https://github.com/contentways/poweradmin-cli/releases):

```bash
# Linux (amd64)
curl -L https://github.com/contentways/poweradmin-cli/releases/latest/download/poweradmin-cli_Linux_x86_64.tar.gz | tar xz
sudo mv poweradmin /usr/local/bin/
```

### Via go install

```bash
go install github.com/contentways/poweradmin-cli/v3@latest
```

### Docker

```bash
docker pull contentwaysorg/poweradmin-cli:latest

docker run --rm \
  -e POWERADMIN_URL=https://dns.example.com \
  -e POWERADMIN_API_KEY=pwa_... \
  contentwaysorg/poweradmin-cli:latest zones list
```

### From source

```bash
git clone git@github.com:contentways/poweradmin-cli.git
cd poweradmin-cli
make build
```

The binary is placed at `build/poweradmin`.

## Configuration

Credentials are resolved in the following order of precedence:

| Source | Example |
|--------|---------|
| CLI flags | `-u`, `-k` |
| Environment variables | `POWERADMIN_URL`, `POWERADMIN_API_KEY` |
| Config file | `~/.config/poweradmin/config.yaml` |

### Config file

```yaml
url: https://dns.example.com
api_key: pwa_your_api_key_here
```

Create the config directory and file:

```bash
mkdir -p ~/.config/poweradmin
cat > ~/.config/poweradmin/config.yaml << 'EOF'
url: https://dns.example.com
api_key: pwa_your_api_key_here
EOF
```

### Environment variables

```bash
export POWERADMIN_URL=https://dns.example.com
export POWERADMIN_API_KEY=pwa_your_api_key_here
```

### CLI flags

```bash
poweradmin zones list -u https://dns.example.com -k pwa_...
```

## Shell Completion

Shell completion supports Tab completion for command names, flags and values
including zone names, usernames and group names fetched live from the API.

### zsh (Oh My Zsh)

```bash
poweradmin completion zsh > ~/.oh-my-zsh/completions/_poweradmin
source ~/.zshrc
```

### bash

```bash
poweradmin completion bash > ~/.bash_completion.d/poweradmin
source ~/.bash_completion.d/poweradmin
```

## Usage

### Global Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--url` | `-u` | Poweradmin URL |
| `--api-key` | `-k` | Poweradmin API key |
| `--output` | `-o` | Output format: `table`, `full`, `json`, `yaml` |
| `--no-header` | | Suppress table header row |
| `--quiet` | `-q` | Only print ID (create) or suppress output (delete) |
| `--yes` | `-y` | Skip delete confirmation prompt |
| `--verbose` | `-v` | Log HTTP requests/responses to stderr for debugging |
| `--dry-run` | | Show what would be deleted without making changes (delete commands) |

### Verbose Mode

The `--verbose` (`-v`) flag logs each HTTP request to stderr — method,
path, status code, and duration — useful for debugging connection issues
or unexpected API responses without affecting stdout, so it's safe to
combine with scripting and piping. Starting with v3.8.0, the CLI omits query strings
from debug logs and masks transport errors for filtered requests. Avoid
putting confidential values in shell history or shared logs.

```bash
poweradmin --verbose zones list
```

```
[poweradmin] GET zones -> 200 (126ms)
ID    NAME                 TYPE
...
```

### Interactive Mode

> **Feature preview:** Interactive mode is new and its prompts/flow may
> change in a future release. Feedback is welcome.

The `create` commands for zones, users, groups, permission templates and
records support an `--interactive` (`-i`) flag. When set, any required
value not already supplied via flag or argument is prompted for
interactively, followed by a summary and confirmation before the resource
is created.

```bash
poweradmin zones create --interactive
```

The `delete` commands support `--interactive` as well, but with a
different flow: instead of prompting for identifying flags, all
resources are listed and you pick zero or more via a multi-select
(arrow keys to navigate, space to toggle, enter to confirm), followed
by a summary and confirmation before deletion.

```bash
poweradmin zones delete --interactive
```

### Dry Run Mode

Use `--dry-run` to preview a deletion without confirmation. Resolving names
and interactive selections can require reads. Bulk previews and RRSet
replacement previews send requests to the server. Read the
[compatibility notes](docs/record-changes.md#server-support) before using them.

```bash
poweradmin zones delete --name example.com --dry-run
poweradmin zones delete --interactive --dry-run
```

### Search, sorting and pagination (v3.8.0)

Use these options with `zones`, `records`, `rrsets`, `users`, `groups` and
`permission-templates`. Check each command's `list --help` for sort fields.

```bash
poweradmin zones list --query example --sort name --order desc --page 2 --per-page 25
poweradmin records list --zone-name example.com --type A --content-filter 192.0.2.
poweradmin users list --active=false --per-page 10
poweradmin permission-templates list --type group --sort name
```

Omit both paging flags to fetch all results. Either flag selects a single
page, defaulting to page 1 and 100 items per page. Structured output reports
the number of returned items. To preserve lexical ordering, the CLI fetches all matches before paging
when sorting zones by name, users by username, full name or email, or
records by name or content. Zone type, case-sensitive zone name and user
activity filters also run before paging.

The CLI checks returned rows against `--query`. If an older server ignores
the search, full lists are filtered locally. A server page with nonmatching
rows or inconsistent pagination fails. Omit both paging flags to request
a full list in that case. Older servers may ignore sorting on server pages.

### Zones

**New in v3.8.0.** Zone creation can return signing results and records
shadowed in the parent zone. Check stderr for warnings or use JSON or YAML
for details. Signing runs before additional `--nameserver` records are
created. A signing failure leaves the zone in place. If adding a nameserver
fails, the command exits with an error that identifies the existing zone.

```bash
# List all zones
poweradmin zones list
poweradmin zones list -o json

# Filter and sort zones
poweradmin zones list --type NATIVE
poweradmin zones list --name-filter contentways
poweradmin zones list --sort name

# Get a zone by name or ID
poweradmin zones get --name example.com
poweradmin zones get --id 42 -o json

# Create a zone with nameservers
poweradmin zones create example.com
poweradmin zones create example.com \
  --nameserver ns1.example.com,ns2.example.com,ns3.example.com

# v3.8.0 supports templates that supply NS records before signing
poweradmin zones create example.org --template-id 3 --enable-dnssec -o json

# Create a zone interactively
poweradmin zones create --interactive

# Create and capture the ID
ZONE_ID=$(poweradmin zones create example.com -q)

# Delete a zone
poweradmin zones delete --name example.com
poweradmin zones delete --name example.com --yes

# Delete zones interactively (multi-select)
poweradmin zones delete --interactive

# Preview what would be deleted without making changes
poweradmin zones delete --name example.com --dry-run
poweradmin zones delete --interactive --dry-run

# Export a zone as BIND zone file
poweradmin zones export --name example.com
poweradmin zones export --name example.com > example.com.zone

# Import a zone from a BIND zone file
poweradmin zones import --file example.com.zone
poweradmin zones import --file example.com.zone --zone-name example.com
poweradmin zones import --file example.com.zone --create-zone
poweradmin zones import --file example.com.zone --dry-run

# List all metadata entries for a zone
poweradmin zones metadata list --name example.com
poweradmin zones metadata list --name example.com -o json

# Get metadata for a specific kind
poweradmin zones metadata get --name example.com --kind ALLOW-AXFR-FROM

# Set (replace) metadata values for a kind
poweradmin zones metadata set --name example.com \
  --kind ALLOW-AXFR-FROM \
  --values 192.0.2.10,AUTO-NS

# Delete metadata for a kind
poweradmin zones metadata delete --name example.com --kind ALLOW-AXFR-FROM --yes
```

### DNSSEC

Key management and rectify need Poweradmin 4.5 or newer. Changing DNSSEC
requires the `zone_dnssec_manage_own` permission for the zone.

```bash
# Show the DNSSEC status and the DS records to publish at the registrar
poweradmin zones dnssec status --name example.com

# Sign / unsign a zone
poweradmin zones dnssec enable --name example.com
poweradmin zones dnssec disable --name example.com --yes

# Manage keys (new keys are inactive unless --active is set)
poweradmin zones dnssec keys list --name example.com
poweradmin zones dnssec keys add --name example.com --type csk --algorithm ecdsa256 --bits 256 --active
poweradmin zones dnssec keys deactivate --name example.com --key-id 3
poweradmin zones dnssec keys activate --name example.com --key-id 3
poweradmin zones dnssec keys delete --name example.com --key-id 3 --yes

# Rectify a signed zone
poweradmin zones dnssec rectify --name example.com
```

### Records

**New in v3.8.0.** Use `--comment` to store a DNS record comment on a supporting
server. On PowerDNS API backends the comment is shared by the RRSet.
Omit the flag on update to preserve the comment, or pass `--comment=''` to
clear it. Use `-o full`, JSON or YAML to see comments in a list.

```bash
poweradmin records create --zone-name example.com --name www.example.com \
  --type A --content 192.0.2.10 --comment "Web server" --create-ptr
poweradmin records list --zone-name example.com --comment-filter Web -o full
poweradmin records update --zone-name example.com --id "$RECORD_ID" \
  --content 192.0.2.11 --update-ptr --comment=''
```

PTR operations require an A or AAAA record and access to the reverse zone.
A warning on stderr can indicate a successful forward write with an
unconfirmed PTR or comment. A missing comment field cannot confirm a
removal. If the server accepts a write but returns no usable record ID, the
CLI exits with an error. Check the stored record before retrying.

```bash
# List all records in a zone
poweradmin records list --zone-name example.com
poweradmin records list --zone-name example.com --type A
poweradmin records list --zone-name example.com --sort type
poweradmin records list --zone-name example.com -o json

# Get a record by ID
poweradmin records get --zone-name example.com --id <record-id>

# Create a record
poweradmin records create \
  --zone-name example.com \
  --name www.example.com \
  --type A \
  --content 1.2.3.4 \
  --ttl 3600

# Create a record interactively
poweradmin records create --interactive

# Create and capture the ID
RECORD_ID=$(poweradmin records create \
  --zone-name example.com \
  --name www.example.com \
  --type A \
  --content 1.2.3.4 -q)

# Update a record
poweradmin records update \
  --zone-name example.com \
  --id <record-id> \
  --content 5.6.7.8

# Delete a record
poweradmin records delete \
  --zone-name example.com \
  --id <record-id> --yes

# Delete records interactively (pick a zone, then multi-select records)
poweradmin records delete --interactive

# Preview what would be deleted without making changes
poweradmin records delete --zone-name example.com --id <record-id> --dry-run
```

### Bulk changes and record sets (v3.8.0)

Use `records bulk` for batches and `rrsets` to manage all records with one
owner and type. See [file formats, previews and conditional writes](docs/record-changes.md)
for examples and server requirements.

```bash
poweradmin rrsets list --zone-name example.com --type A
poweradmin rrsets get --zone-name example.com --name www --type A -o json
```

### API keys (v3.8.0)

Use `poweradmin api-keys` over HTTPS to manage credentials, inspect their
scope and maintain dedicated permission templates. See the [API key guide](docs/api-keys.md)
for server prerequisites, secure file storage and scope checks.

```bash
poweradmin api-keys list
poweradmin api-keys templates list
```

### Users

```bash
# List all users
poweradmin users list
poweradmin users list --active
poweradmin users list --active=false
poweradmin users list --sort username

# Get a user by name or ID
poweradmin users get --name patrick
poweradmin users get --id 1

# Create a user (password will be prompted)
poweradmin users create \
  --username patrick \
  --email patrick@example.com \
  --fullname "Patrick Omland"

# Create a user interactively
poweradmin users create --interactive

# Create a user with password via flag (not recommended)
poweradmin users create \
  --username patrick \
  --password secret123 \
  --email patrick@example.com

# Update a user
poweradmin users update --name patrick --email new@example.com
poweradmin users update --id 1 --active=false

# Delete a user
poweradmin users delete --name patrick --yes

# Delete a user who still owns zones, handing them over to another user
poweradmin users delete --name patrick --transfer-to anna --yes

# Delete users interactively (multi-select)
poweradmin users delete --interactive

# Preview what would be deleted without making changes
poweradmin users delete --name patrick --dry-run

# Assign a permission template
poweradmin users set-permission-template --name patrick --template-id 2
```

### Groups

```bash
# List all groups
poweradmin groups list
poweradmin groups list -o json

# Get a group by name or ID
poweradmin groups get --name Administrators
poweradmin groups get --id 1

# Create a group
poweradmin groups create --name "Zone Editors" --description "Can edit zone records"
GROUP_ID=$(poweradmin groups create --name "Zone Editors" -q)

# Create a group interactively
poweradmin groups create --interactive

# Update a group
poweradmin groups update --name "Zone Editors" --new-name "DNS Editors"

# Delete a group
poweradmin groups delete --name "DNS Editors" --yes

# Delete groups interactively (multi-select)
poweradmin groups delete --interactive

# Preview what would be deleted without making changes
poweradmin groups delete --name "Zone Editors" --dry-run

# Manage members
poweradmin groups members list --name Administrators
poweradmin groups members add --group-id 1 --user-id 2
poweradmin groups members remove --group-id 1 --user-id 2

# Manage zones
poweradmin groups zones list --name Administrators
poweradmin groups zones add --group-id 1 --zone-id 78
poweradmin groups zones remove --group-id 1 --zone-id 78
```

### Permission Templates

```bash
# List all permission templates
poweradmin permission-templates list
poweradmin permission-templates list -o json

# Get a template by name or ID (shows full permission list)
poweradmin permission-templates get --name Administrator
poweradmin permission-templates get --id 1 -o json

# Create a template
poweradmin permission-templates create --name "Zone Editors" --description "Can edit zone records"
poweradmin permission-templates create --name "Zone Editors" --type group --permissions 1,2,3

# Create a template interactively
poweradmin permission-templates create --interactive

# Create and capture the ID
PT_ID=$(poweradmin permission-templates create --name "Zone Editors" -q)

# Update a template
poweradmin permission-templates update --name "Zone Editors" --new-name "DNS Editors"
poweradmin permission-templates update --name "Zone Editors" --permissions 1,2,3,4

# Delete a template
poweradmin permission-templates delete --name "Zone Editors" --yes

# Delete templates interactively (multi-select)
poweradmin permission-templates delete --interactive

# Preview what would be deleted without making changes
poweradmin permission-templates delete --name "Zone Editors" --dry-run
```

### Server

Requires Poweradmin 4.5 or newer and the `server_status_view` permission
(administrators have it implicitly).

```bash
# Running state, version and uptime of the PowerDNS server
poweradmin server status

# Selected or all metrics
poweradmin server status --metrics uptime,udp-queries
poweradmin server status --show-metrics -o json

# Also probe the autoprimary servers (needs supermaster_view)
poweradmin server status --include-slaves
```

`server status` exits with a non-zero status when PowerDNS is not reachable,
so it can be used directly in monitoring checks.

### Version

```bash
poweradmin version
```

## Output Formats

| Flag | Description |
|------|-------------|
| `-o table` | Human-readable aligned table, long content truncated (default) |
| `-o full` | Human-readable aligned table, full content |
| `-o json` | JSON output, suitable for scripting and piping into `jq` |
| `-o yaml` | YAML output, suitable for piping into tools like `yq` |

Color output is automatically enabled when stdout is a terminal and suppressed
when piping or redirecting output.

## Scripting

```bash
# Get all zone IDs
poweradmin zones list -o json | jq '.zones[].id'

# Create a zone and immediately add a record
ZONE_ID=$(poweradmin zones create example.com -q)
poweradmin records create \
  --zone-id $ZONE_ID \
  --name www.example.com \
  --type A \
  --content 1.2.3.4

# Delete all records of a specific type
poweradmin records list --zone-name example.com --type TXT -o json \
  | jq -r '.records[].id' \
  | xargs -I{} poweradmin records delete --zone-name example.com --id {} --yes

# Backup all zones as BIND zone files
poweradmin zones list -o json | jq -r '.zones[].name' | \
  xargs -I{} sh -c 'poweradmin zones export --name {} > {}.zone'

# Migrate a zone to a new Poweradmin instance
poweradmin zones export --name example.com > example.com.zone
POWERADMIN_URL=https://new-dns.example.com \
  poweradmin zones import --file example.com.zone --create-zone
```

### Renamed commands

Some subcommands moved into groups. The old names still work but are hidden
from the help and print a deprecation note; they will be removed in the next
major release.

| Old                         | New                            |
| --------------------------- | ------------------------------ |
| `zones metadata-get`        | `zones metadata get`           |
| `zones metadata-set`        | `zones metadata set`           |
| `zones metadata-delete`     | `zones metadata delete`        |
| `groups member-add`         | `groups members add`           |
| `groups member-remove`      | `groups members remove`        |
| `groups zone-add`           | `groups zones add`             |
| `groups zone-remove`        | `groups zones remove`          |

`zones metadata`, `groups members` and `groups zones` without a subcommand
still list, like their new `list` subcommands.

## Security

Verify the image with [Cosign](https://github.com/sigstore/cosign) using
the exact version and the identity of the release workflow.

```bash
tag=v3.8.0
cosign verify \
  --certificate-identity="https://github.com/contentways/poweradmin-cli/.github/workflows/release.yml@refs/tags/$tag" \
  --certificate-oidc-issuer="https://token.actions.githubusercontent.com" \
  "contentwaysorg/poweradmin-cli:${tag#v}"
```

Starting with the first release after v3.8.0, the workflow also generates a
signed checksum manifest and an SPDX software bill of materials. See the
[release guide](docs/releases.md) for verification and retry instructions.

## Documentation

Full reference documentation is available in [docs/reference](docs/reference/).

## License

[Apache-2.0](LICENSE) — Copyright (c) 2026 Contentways
