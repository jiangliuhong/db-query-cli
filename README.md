# db-query-cli

`db-query-cli` is a Go CLI for AI agents that need safe database metadata inspection and bounded read-only querying.

Phase 1 does not connect to databases yet. It establishes the CLI foundation, YAML configuration, source inspection, output formats, exit codes, and redaction rules.

## Installation

```bash
go build -o db-query-cli ./cmd/db-query-cli
```

## Configuration

Configuration is YAML and supports multiple named sources under `sources:`.

The CLI reads:

1. Global config: `~/.db-query-cli-config`
2. Local config: `.db-query-cli-config` in the command execution directory

If both files define the same source name, the local `.db-query-cli-config` source replaces the whole global source. There is no field-level merge.

Example:

```yaml
sources:
  local-mysql:
    type: mysql
    host: 127.0.0.1
    port: 3306
    database: app
    user: root
    password: local-secret
    timeout: 5s
    default_limit: 100

  prod-mysql:
    type: mysql
    dsn: ${DB_DSN}
    password: ${DB_PASSWORD}
    default_limit: 100
```

Secrets may be written directly or referenced with `${ENV_NAME}`. Examples should prefer environment variables for project-local config.

## Commands

List configured sources:

```bash
db-query-cli sources
db-query-cli sources --json
```

Inspect one source without exposing credentials:

```bash
db-query-cli source get prod-mysql
db-query-cli source get prod-mysql --format json
```

Future source-aware database commands use:

```bash
db-query-cli --source prod-mysql <command>
db-query-cli -s prod-mysql <command>
```

## Output Formats

Human-readable output is the default. Lists use tables; detail views use key-value output.

JSON output is enabled with `--json` or `--format json` and uses this envelope:

```json
{
  "ok": true,
  "data": {},
  "meta": {
    "format_version": "v1"
  },
  "warnings": [],
  "error": null
}
```

Errors use the same envelope with `ok: false` and an `error` object containing `code`, `message`, and `details`.

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | success |
| `1` | generic error |
| `2` | usage or invalid args |
| `3` | config error |
| `4` | source not found or invalid source |
| `5` | secret/env resolution error |
| `6` | output/render error |

Database connection errors are defined in a later phase.

## Safety

- `source get` and `sources` only render redacted source data.
- Passwords, DSNs, resolved environment secret values, and URL userinfo must not appear in human output, JSON output, errors, or logs.
- Phase 1 does not connect to databases yet.
