# Requirements: db-query-cli

**Defined:** 2026-04-23
**Core Value:** AI agents can inspect database structure and run bounded read-only queries without exposing write capability or ambiguous output.

## v1 Requirements

### Configuration

- [ ] **CONF-01**: User can define named database sources in `~/.db-query-cli-config`.
- [ ] **CONF-02**: User can define named database sources in a config file in the command execution directory.
- [ ] **CONF-03**: The CLI resolves config with current directory values taking precedence over `~/.db-query-cli-config`.
- [ ] **CONF-04**: The CLI can reference secrets through environment variables without printing secret values.
- [ ] **CONF-05**: User can list configured sources and inspect a redacted source definition.

### CLI Interface

- [ ] **CLI-01**: User can select a source by name for every database operation.
- [ ] **CLI-02**: CLI output defaults to human-readable mode.
- [ ] **CLI-03**: User can request JSON output for every command.
- [ ] **CLI-04**: JSON output uses a stable response envelope suitable for AI agent parsing.
- [ ] **CLI-05**: CLI returns stable non-zero exit codes and structured errors for failures.

### Database Support

- [ ] **DB-01**: CLI can connect to MySQL 5.x sources.
- [ ] **DB-02**: CLI can connect to MySQL 8.x sources.
- [ ] **DB-03**: CLI can connect to StarRocks sources through the MySQL protocol.
- [ ] **DB-04**: CLI can connect to PostgreSQL sources.
- [ ] **DB-05**: CLI can ping a selected source and report connection status safely.

### Metadata

- [ ] **META-01**: User can list databases or schemas for a selected source.
- [ ] **META-02**: User can list tables for a selected database or schema.
- [ ] **META-03**: User can inspect columns for a selected table.
- [ ] **META-04**: User can inspect indexes for a selected table.
- [ ] **META-05**: User can inspect create-table DDL or equivalent table definition where supported.
- [ ] **META-06**: User can retrieve bounded sample rows for a selected table.

### Query Safety

- [ ] **SAFE-01**: CLI rejects write, DDL, administrative, and multi-statement SQL by default.
- [ ] **SAFE-02**: CLI only executes read-only query statements that pass validation.
- [ ] **SAFE-03**: CLI enforces a default row limit for query and sample commands.
- [ ] **SAFE-04**: CLI enforces a configurable maximum row limit.
- [ ] **SAFE-05**: CLI enforces query timeout by context.
- [ ] **SAFE-06**: CLI redacts credentials from logs, errors, human output, and JSON output.

### Agent Integration

- [ ] **AGNT-01**: Repository includes a Codex skill definition that calls the CLI for metadata and query operations.
- [ ] **AGNT-02**: Skill usage examples show JSON-mode commands for agent parsing.
- [ ] **AGNT-03**: Skill guidance documents safe query defaults and mutation restrictions.

## v2 Requirements

### Extended Metadata

- **XMETA-01**: User can inspect StarRocks-specific catalogs, partitions, materialized views, and table properties.
- **XMETA-02**: User can request explain plans for read-only queries.
- **XMETA-03**: User can configure sensitive column masking rules.

### Integrations

- **INTG-01**: CLI can expose MCP tools for metadata and read-only query operations.
- **INTG-02**: CLI can generate config templates interactively.

## Out of Scope

| Feature | Reason |
|---------|--------|
| MCP server | User explicitly deferred MCP; v1 integrates through a skill shelling out to the CLI. |
| Write operations | Unsafe for agent-driven database access. |
| Interactive SQL REPL | Agents need deterministic commands and structured results. |
| Unbounded export | Not aligned with metadata/query inspection and risky for agent context size. |
| GUI/TUI | Human-readable CLI output is enough for v1. |

## Traceability

| Requirement | Phase | Status |
|-------------|-------|--------|
| CONF-01 | Phase 1 | Pending |
| CONF-02 | Phase 1 | Pending |
| CONF-03 | Phase 1 | Pending |
| CONF-04 | Phase 1 | Pending |
| CONF-05 | Phase 1 | Pending |
| CLI-01 | Phase 1 | Pending |
| CLI-02 | Phase 1 | Pending |
| CLI-03 | Phase 1 | Pending |
| CLI-04 | Phase 1 | Pending |
| CLI-05 | Phase 1 | Pending |
| DB-01 | Phase 2 | Pending |
| DB-02 | Phase 2 | Pending |
| DB-03 | Phase 4 | Pending |
| DB-04 | Phase 3 | Pending |
| DB-05 | Phase 2 | Pending |
| META-01 | Phase 2 | Pending |
| META-02 | Phase 2 | Pending |
| META-03 | Phase 2 | Pending |
| META-04 | Phase 2 | Pending |
| META-05 | Phase 2 | Pending |
| META-06 | Phase 2 | Pending |
| SAFE-01 | Phase 2 | Pending |
| SAFE-02 | Phase 2 | Pending |
| SAFE-03 | Phase 2 | Pending |
| SAFE-04 | Phase 2 | Pending |
| SAFE-05 | Phase 2 | Pending |
| SAFE-06 | Phase 1 | Pending |
| AGNT-01 | Phase 5 | Pending |
| AGNT-02 | Phase 5 | Pending |
| AGNT-03 | Phase 5 | Pending |

**Coverage:**
- v1 requirements: 30 total
- Mapped to phases: 30
- Unmapped: 0

---
*Requirements defined: 2026-04-23*
*Last updated: 2026-04-23 after initial definition*
