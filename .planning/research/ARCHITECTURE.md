# Architecture Research

## Recommended Components

| Component | Responsibility |
|-----------|----------------|
| `cmd/db-query-cli` | CLI entry point and command wiring. |
| `internal/config` | Load, merge, validate, and redact configuration. |
| `internal/source` | Data source model and DSN construction. |
| `internal/db` | Driver registration, connection creation, ping, timeout handling. |
| `internal/dialect` | Dialect interface and MySQL, StarRocks, PostgreSQL implementations. |
| `internal/queryguard` | Read-only statement validation, limit enforcement, timeout policy. |
| `internal/result` | Normalized result sets, metadata models, JSON envelope. |
| `internal/render` | Human-readable tables and JSON output. |
| `internal/errors` | Stable error codes and exit code mapping. |

## Data Flow

1. CLI parses command, source name, output mode, and query-specific flags.
2. Config loader reads `~/.db-query-cli-config`, then local config, then merges with local precedence.
3. Source resolver validates the selected data source and builds a DSN without logging secrets.
4. DB layer opens a bounded connection with context timeout.
5. Dialect adapter builds metadata SQL or query guard validates user SQL.
6. Executor scans rows into typed, JSON-safe values.
7. Renderer emits either human-readable output or JSON envelope.

## Build Order

1. Config model and source resolution.
2. CLI skeleton and output envelope.
3. Database connection abstraction.
4. MySQL metadata/query support.
5. PostgreSQL adapter.
6. StarRocks adapter.
7. Skill integration docs/examples.
