# Stack Research

## Recommendation

Use Go 1.25 with a conventional `cmd/` plus `internal/` layout, `database/sql` as the cross-database execution abstraction, and database-specific adapters for metadata SQL.

## Core Libraries

| Concern | Recommendation | Rationale | Confidence |
|---------|----------------|-----------|------------|
| CLI framework | `github.com/spf13/cobra` | Mature command tree, flags, help text, shell-friendly UX. Latest observed release: v1.10.1. | High |
| MySQL driver | `github.com/go-sql-driver/mysql` | Pure Go `database/sql` driver; supports MySQL 5.7+ and MySQL 8.x. | High |
| StarRocks driver path | MySQL driver via MySQL protocol | StarRocks documents MySQL protocol compatibility and MySQL-format DSNs. | High |
| PostgreSQL driver | `github.com/jackc/pgx/v5/stdlib` | `pgx` v5 is the stable PostgreSQL driver family and exposes a `database/sql` adapter. | High |
| Config parser | `github.com/pelletier/go-toml/v2` | TOML is readable for local config and supports strict decoding. Latest observed v2.3.0. | Medium |
| Human tables | Start with standard formatting or `olekukonko/tablewriter`; avoid heavy TUI | CLI output should be deterministic and easy to test. | Medium |
| JSON output | Go `encoding/json` | Stable, dependency-free machine output. | High |
| SQL parsing/safety | Start with conservative statement classifier; add parser only if needed | For v1, reject anything not clearly a single read-only query. | Medium |

## Go 1.25 Notes

Go 1.25 keeps the Go 1 compatibility promise and has no language changes that affect ordinary Go programs. `database/sql` remains the standard generic interface around SQL-like databases and must be used with a driver.

## Sources

- Go 1.25 release notes: https://go.dev/doc/go1.25
- Go `database/sql`: https://pkg.go.dev/database/sql@go1.25.4
- go-sql-driver/mysql README: https://github.com/go-sql-driver/mysql
- pgx v5 docs: https://pkg.go.dev/github.com/jackc/pgx/v5
- StarRocks architecture / protocol docs: https://docs.starrocks.io/docs/introduction/Architecture/
- StarRocks Rill integration DSN examples: https://docs.starrocks.io/docs/integrations/BI_integrations/Rill/
- Cobra releases: https://github.com/spf13/cobra/releases
- go-toml/v2 docs: https://pkg.go.dev/github.com/pelletier/go-toml/v2
