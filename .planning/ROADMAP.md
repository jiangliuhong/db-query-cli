# Roadmap: db-query-cli

**Created:** 2026-04-23
**Granularity:** Coarse
**Mode:** YOLO

## Overview

| Phase | Name | Goal | Requirements | Status |
|-------|------|------|--------------|--------|
| 1 | CLI Foundation and Config | Establish the Go CLI, config precedence, output envelope, and redaction baseline. | CONF-01..05, CLI-01..05, SAFE-06 | Pending |
| 2 | MySQL Core and Safety | Implement MySQL-compatible connection, metadata, read-only query execution, and safety guardrails. | DB-01, DB-02, DB-05, META-01..06, SAFE-01..05 | Pending |
| 3 | PostgreSQL Adapter | Add PostgreSQL connection and metadata behavior through the shared command surface. | DB-04 | Pending |
| 4 | StarRocks Adapter | Add StarRocks support through MySQL protocol with StarRocks-specific source type and compatibility checks. | DB-03 | Pending |
| 5 | Agent Skill and Release Hardening | Add Codex skill integration, examples, docs, and release readiness checks. | AGNT-01..03 | Pending |

## Phase Details

### Phase 1: CLI Foundation and Config

**Goal:** A user can install/run the CLI, define sources globally and locally, select a source, and receive stable human or JSON output without leaking secrets.

**Requirements:** CONF-01, CONF-02, CONF-03, CONF-04, CONF-05, CLI-01, CLI-02, CLI-03, CLI-04, CLI-05, SAFE-06

**Success Criteria:**
1. `db-query-cli sources` reads both global and local config and marks which source definition wins.
2. `db-query-cli source get <name>` prints redacted source details in human and JSON modes.
3. Missing config, missing source, invalid source, and secret resolution errors return stable error codes.
4. No command prints passwords, raw DSNs, or secret environment variable values.

### Phase 2: MySQL Core and Safety

**Goal:** MySQL 5.x/8.x sources support ping, metadata inspection, bounded samples, and guarded read-only queries.

**Requirements:** DB-01, DB-02, DB-05, META-01, META-02, META-03, META-04, META-05, META-06, SAFE-01, SAFE-02, SAFE-03, SAFE-04, SAFE-05

**Success Criteria:**
1. A configured MySQL source can be pinged and queried for databases, tables, columns, indexes, DDL, and sample rows.
2. `query` executes a valid `SELECT` and returns bounded results in human and JSON modes.
3. Mutation, DDL, administrative, and multi-statement SQL are rejected before execution.
4. Query and sample commands enforce default limit, max limit, and timeout.

### Phase 3: PostgreSQL Adapter

**Goal:** PostgreSQL sources work through the same command names and output contracts as MySQL sources.

**Requirements:** DB-04

**Success Criteria:**
1. A configured PostgreSQL source can be pinged.
2. Metadata commands return PostgreSQL schemas, tables, columns, indexes, and table definition equivalents.
3. Read-only query safety behavior matches Phase 2.
4. Existing MySQL tests remain green after adding the adapter.

### Phase 4: StarRocks Adapter

**Goal:** StarRocks sources work through the MySQL protocol while preserving a distinct source type for compatibility and future StarRocks-specific metadata.

**Requirements:** DB-03

**Success Criteria:**
1. A configured StarRocks source can be pinged through the MySQL protocol.
2. Metadata and sample/query commands work for common StarRocks tables.
3. Output metadata identifies the source type as StarRocks, not generic MySQL.
4. Unsupported StarRocks metadata features fail with clear structured errors.

### Phase 5: Agent Skill and Release Hardening

**Goal:** AI agents can reliably use the CLI through a project skill with documented safe commands.

**Requirements:** AGNT-01, AGNT-02, AGNT-03

**Success Criteria:**
1. Repository includes a Codex skill that explains when and how to call `db-query-cli`.
2. Skill examples use JSON mode for agent parsing and avoid unsafe SQL.
3. README documents installation, config, supported databases, command examples, JSON envelope, and safety limits.
4. Release checks cover unit tests, command behavior tests, and representative JSON output snapshots.

## Requirement Coverage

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
| SAFE-06 | Phase 1 | Pending |
| DB-01 | Phase 2 | Pending |
| DB-02 | Phase 2 | Pending |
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
| DB-04 | Phase 3 | Pending |
| DB-03 | Phase 4 | Pending |
| AGNT-01 | Phase 5 | Pending |
| AGNT-02 | Phase 5 | Pending |
| AGNT-03 | Phase 5 | Pending |

**Coverage:** 30/30 v1 requirements mapped.
