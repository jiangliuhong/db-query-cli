# AGENTS.md

## Project

db-query-cli

## Current Goal

Build a Go 1.25 CLI that lets AI agents safely inspect database metadata and run bounded read-only queries against MySQL 5.x, MySQL 8.x, StarRocks, and PostgreSQL.

## Core Value

AI agents can inspect database structure and run bounded read-only queries without exposing write capability or ambiguous output.

## Key Constraints

- Use Go 1.25.
- Default output is human-readable.
- JSON output must be available for every command.
- Global config lives at `~/.db-query-cli-config`.
- Local command-directory config overrides global config.
- No MCP support in v1.
- Mutation SQL, DDL, administrative statements, multi-statements, unbounded queries, and secret leakage must be blocked.

## Recommended Stack

- CLI: `github.com/spf13/cobra`
- Cross-database execution: Go `database/sql`
- MySQL and StarRocks: `github.com/go-sql-driver/mysql`
- PostgreSQL: `github.com/jackc/pgx/v5/stdlib`
- Config parsing: `github.com/pelletier/go-toml/v2`
- JSON: Go `encoding/json`

## Planning References

- Project context: `.planning/PROJECT.md`
- Requirements: `.planning/REQUIREMENTS.md`
- Roadmap: `.planning/ROADMAP.md`
- State: `.planning/STATE.md`
- Research: `.planning/research/`

## Next Phase

Phase 1: CLI Foundation and Config.

Goal: A user can install/run the CLI, define sources globally and locally, select a source, and receive stable human or JSON output without leaking secrets.
