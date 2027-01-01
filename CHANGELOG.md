# Changelog

## [v3.8.2](https://github.com/contentways/poweradmin-cli/releases/tag/v3.8.2)

### Bug Fixes

- **release**: bind attestations to platform digests and retry signature lookups

## [v3.8.1](https://github.com/contentways/poweradmin-cli/releases/tag/v3.8.1)

### Bug Fixes

- **release**: build with Go 1.26.12 and verify artifacts before publication

## [v3.8.0](https://github.com/contentways/poweradmin-cli/releases/tag/v3.8.0)

### Features

- adopt SDK v5 and add list options, record comments, PTR and zone results
- **records**: manage bulk operations and versioned RRsets
- **api-keys**: manage credentials, scopes and dedicated permission templates

## [v3.7.0](https://github.com/contentways/poweradmin-cli/releases/tag/v3.7.0)

### Features

- **server**: add server status command
- **dnssec**: add zones dnssec commands

### Bug Fixes

- **dnssec**: clearer messages for added and toggled keys

## [v3.6.0](https://github.com/contentways/poweradmin-cli/releases/tag/v3.6.0)

### Features

- **records**: show priority and keep long content from breaking the table

## [v3.5.0](https://github.com/contentways/poweradmin-cli/releases/tag/v3.5.0)

### Features

- migrate to poweradmin-go v4

### Bug Fixes

- feed accessible prompts one line at a time

## [v3.4.0](https://github.com/contentways/poweradmin-cli/releases/tag/v3.4.0)

### Features

- add --dry-run flag to all delete commands

## [v3.3.1](https://github.com/contentways/poweradmin-cli/releases/tag/v3.3.1)

### Bug Fixes

- guard against nil zone/user/group in Resolve helpers

## [v3.3.0](https://github.com/contentways/poweradmin-cli/releases/tag/v3.3.0)

### Features

- add --interactive multi-select to zones delete
- add --interactive multi-select to delete commands
- add --verbose flag for HTTP request/response debug logging
- add --verbose flag for HTTP request/response debug logging

## [v3.2.0](https://github.com/contentways/poweradmin-cli/releases/tag/v3.2.0)

### Features

- add --interactive flag to zones create
- add --interactive flag to zones/users/groups/permission-templates create
- mark --interactive as feature preview

### Bug Fixes

- set zone-name flag from interactive prompt in records create

## [v3.1.0](https://github.com/contentways/poweradmin-cli/releases/tag/v3.1.0)

### Features

- Add Yaml Output
- Add Yaml Output
- Add Yaml Annotations to Schema and add New test Function for YAML
- add yaml output format alongside json

## [v3.0.1](https://github.com/contentways/poweradmin-cli/releases/tag/v3.0.1)

### Bug Fixes

- correct module path suffix to /v3 to match tagged major version

## [v3.0.0](https://github.com/contentways/poweradmin-cli/releases/tag/v3.0.0)

### Features

- **BREAKING**: move module path to github.com/contentways/poweradmin-cli/v2

## [v2.1.0](https://github.com/contentways/poweradmin-cli/releases/tag/v2.1.0)

### Features

- add zone metadata commands (list, get, set, delete)

## [v2.0.1](https://github.com/contentways/poweradmin-cli/releases/tag/v2.0.1)

### Bug Fixes

- derive version/commit from build info when unset via ldflags

## [v2.0.0](https://github.com/contentways/poweradmin-cli/releases/tag/v2.0.0)

### Features

- add --ttl flag for NS records in zones create
- **BREAKING**: migrate module path to github.com/contentways/poweradmin-go/v3

### Bug Fixes

- import sorting
- correct repository case in releaser-pleaser workflow

## [v1.3.0](https://github.com/Contentways/poweradmin-cli/releases/tag/v1.3.0)

### Features

- add --ttl flag for NS records in zones create

## [v1.2.1](https://github.com/Contentways/poweradmin-cli/releases/tag/v1.2.1)

### Bug Fixes

- use GroupNameCompletion for groups commands, add PermissionTemplateNameCompletion

## [v1.2.0](https://github.com/Contentways/poweradmin-cli/releases/tag/v1.2.0)

### Features

- add zones export command for BIND zone file format
- add zones import command with BIND zone file parser
- update README.md
- add permission-templates commands (list, get, create, update, delete)

## [v1.3.0](https://github.com/Contentways/poweradmin-cli/releases/tag/v1.3.0)

### Features

- switch to keyless cosign signing via GitHub OIDC

## [v1.2.0](https://github.com/Contentways/poweradmin-cli/releases/tag/v1.2.0)

### Features

- add cosign image signing to release workflow

## [v1.1.3](https://github.com/Contentways/poweradmin-cli/releases/tag/v1.1.3)

### Bug Fixes

- correct Docker Hub org name to contentwaysorg

## [v1.1.2](https://github.com/Contentways/poweradmin-cli/releases/tag/v1.1.2)

### Bug Fixes

- simplify Dockerfile - use pre-built binary from GoReleaser context

## [v1.2.0](https://github.com/Contentways/poweradmin-cli/releases/tag/v1.2.0)

### Features

- migrate to dockers_v2, update Dockerfile for multi-arch buildx

### Bug Fixes

- use StringSlice for --nameserver flag to support comma-separated values

## [v1.1.0](https://github.com/Contentways/poweradmin-cli/releases/tag/v1.1.0)

### Features

- add delete confirmation prompt with --yes/-y flag
- add --no-header flag to list commands, --quiet/-q to create/delete
- add color output for TTY terminals
- add records get command with client-side ID lookup
- add sort flags, records get, records/users filter, stderr error output, base package refactor
- add shell completion via API for zone, user and group names

## [v0.4.0](https://github.com/Contentways/poweradmin-cli/releases/tag/v0.4.0)

### Features

- add version command with build-time version injection
- add records update command with tests
- add --type and --name-filter flags to zones list
- add record update, version command, zone filters, fix tests

## [v0.3.0](https://github.com/Contentways/poweradmin-cli/releases/tag/v0.3.0)

### Features

- add groups commands (list, get, create, update, delete, members, zones)

### Bug Fixes

- update tests for new schema package JSON output

## [v0.2.0](https://github.com/Contentways/poweradmin-cli/releases/tag/v0.2.0)

### Features

- add short flags -u (--url), -k (--api-key), -o (--output)
- add schema package for clean JSON output, add root objects and omit empty fields
