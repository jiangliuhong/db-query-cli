# Feature Research

## Table Stakes

- Named data sources with type, host, port, database, user, password/env references, TLS options, timeout, and default row limit.
- Config discovery from user home and current working directory with deterministic precedence.
- `ping` command to validate source reachability.
- Metadata commands for databases/schemas, tables, columns, indexes, and DDL.
- Sample rows command with default and max limits.
- Read-only query command with timeout, result limit, and mutation blocking.
- JSON output for every command with consistent envelope fields.
- Human-readable output as the default for local debugging.
- Clear exit codes and structured errors for agent use.

## Differentiators

- Agent-focused JSON schema with stable `data`, `metadata`, `warnings`, and `error` fields.
- Redaction of passwords and optionally sensitive column values.
- Dialect-aware metadata adapters for MySQL, StarRocks, and PostgreSQL.
- Query explain/validation mode before execution.
- Generated skill examples that call the CLI safely.

## Anti-Features

- Write access.
- Interactive REPL.
- Unbounded query output.
- Silent fallback between data sources.
- Exposing secrets in logs, errors, or JSON output.

## Dependencies

Metadata correctness depends on dialect-specific SQL. MySQL and StarRocks overlap through the MySQL protocol, but StarRocks has analytical database differences and may require StarRocks-specific handling for catalogs, materialized views, partitions, and table properties.
