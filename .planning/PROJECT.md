# db-query-cli

## What This Is

`db-query-cli` is a Go 1.25 command-line tool for AI agents that need safe, structured access to database metadata and read-only query results. It supports MySQL 5.x, MySQL 8.x, StarRocks, and PostgreSQL, with output designed for both machine parsing and human inspection.

The tool is invoked by a Codex skill or similar agent skill: the skill decides what command to run, and the CLI performs the database operation with strict safety limits and predictable output.

## Core Value

AI agents can inspect database structure and run bounded read-only queries without exposing write capability or ambiguous output.

## Requirements

### Validated

- [x] Support connection configuration from `~/.db-query-cli-config` and from the current command directory, with current directory config taking precedence. (Phase 1)
- [x] Default to human-readable terminal output while also supporting JSON output for agent parsing. (Phase 1)
- [x] Be implemented in Go 1.25. (Phase 1)

### Active

- [ ] Support MySQL 5.x, MySQL 8.x, StarRocks, and PostgreSQL database targets.
- [ ] Provide metadata commands for databases, tables, columns, indexes, create-table DDL, and sample rows.
- [ ] Provide read-only data query commands for `SELECT`-style queries with enforced limits and timeouts.
- [ ] Block write or mutation SQL and other unsafe operations by default.
- [ ] Be usable from an agent skill that shells out to the CLI.

### Out of Scope

- MCP server support — explicitly deferred; v1 focuses on a shellable CLI used from a skill.
- Write operations such as `INSERT`, `UPDATE`, `DELETE`, DDL, and administrative statements — unsafe for agent-driven database exploration.
- Long-running analytics jobs or unbounded exports — v1 is for inspection and bounded querying, not data movement.
- Interactive SQL REPL — agents need deterministic commands and structured results.
- GUI/TUI application — human-readable output is enough for v1.

## Context

The repository now contains the Phase 1 Go CLI foundation, including the root command, YAML configuration loading, redacted source inspection commands, stable output rendering, and stable application errors.

The primary user is an AI agent, not a human analyst. That changes the interface priorities: commands must be deterministic, errors must be structured, JSON output must be stable, and defaults must protect production databases from accidental writes or runaway queries.

Connection configuration should be available in two locations:

- Global user config: `~/.db-query-cli-config`
- Local project config: config file in the command execution directory

When both exist, the current directory config wins. This lets project-specific agent workflows override a user's global database aliases without mutating global state.

The CLI should expose a small set of composable commands rather than a broad SQL client surface. Expected shape:

- `sources` / `source get` / `ping`
- `schemas` or `databases`
- `tables`
- `columns`
- `indexes`
- `ddl`
- `sample`
- `query`

## Constraints

- **Language**: Go 1.25 — requested project implementation language.
- **Database support**: MySQL 5.x, MySQL 8.x, StarRocks, and PostgreSQL must be first-class v1 targets.
- **Configuration precedence**: current directory config overrides `~/.db-query-cli-config`.
- **Output**: default human-readable mode; JSON mode available through a flag such as `--format json` or `--json`.
- **Safety**: read-only by default, bounded result sets, query timeout, and statement classification before execution.
- **Agent integration**: no MCP in v1; integration happens by creating a skill that executes CLI commands.

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Build as a Go 1.25 CLI | User requested Go 1.25 and the target is a portable shell tool. | Implemented in Phase 1 |
| Use config files instead of requiring DSNs on every command | Agent workflows need named, repeatable data sources without exposing credentials in prompts. | Implemented in Phase 1 |
| Current directory config overrides user config | Project-specific agent tasks should be able to override global defaults safely. | Implemented in Phase 1 |
| Default to human-readable output and opt into JSON | Human inspection remains useful, while agents can request stable JSON. | Implemented in Phase 1 |
| Defer MCP support | User explicitly said v1 should not provide MCP capability. | — Pending |
| Block mutations by default | Agent-driven database access must be safe for production-like data sources. | — Pending |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `$gsd-transition`):
1. Requirements invalidated? Move to Out of Scope with reason.
2. Requirements validated? Move to Validated with phase reference.
3. New requirements emerged? Add to Active.
4. Decisions to log? Add to Key Decisions.
5. "What This Is" still accurate? Update if drifted.

**After each milestone** (via `$gsd-complete-milestone`):
1. Full review of all sections.
2. Core Value check: still the right priority?
3. Audit Out of Scope: reasons still valid?
4. Update Context with current state.

---
*Last updated: 2026-04-24 after Phase 1 completion*
