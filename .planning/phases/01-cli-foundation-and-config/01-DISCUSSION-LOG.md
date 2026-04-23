# Phase 1: CLI Foundation and Config - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-04-23
**Phase:** 1-CLI Foundation and Config
**Areas discussed:** Configuration files, source override rules, secret handling, CLI source flag, JSON envelope, human output, exit codes

---

## Configuration Files

| Option | Description | Selected |
|--------|-------------|----------|
| YAML config | Use YAML for `~/.db-query-cli-config` and project `.db-query-cli-config`. | ✓ |
| Other formats | TOML or JSON were possible alternatives from planning research. | |

**User's choice:** YAML config.
**Notes:** Config lives globally at `~/.db-query-cli-config` and locally in the current project as `.db-query-cli-config`. Multiple data sources are supported.

---

## Source Override Rules

| Option | Description | Selected |
|--------|-------------|----------|
| Entire source override | If global and project configs define the same source, project source replaces the whole global source. | ✓ |
| Field-level merge | Project source only overrides fields it defines. | |
| Error on duplicate | Duplicate source names are invalid. | |

**User's choice:** Entire source override.
**Notes:** This keeps precedence simple and predictable for agent use.

---

## Secret Handling

| Option | Description | Selected |
|--------|-------------|----------|
| Direct values plus `${ENV_NAME}` | Allow literal secrets and environment variable references. | ✓ |
| Env vars only | Require all secrets to come from environment variables. | |
| Both, examples only env | Allow both but examples only show env vars. | |

**User's choice:** Direct values plus `${ENV_NAME}`.
**Notes:** Documentation should still steer users toward env references for safer project configs.

---

## CLI Source Selection

| Option | Description | Selected |
|--------|-------------|----------|
| `--source prod` only | Long flag for source selection. | |
| `-s prod` only | Short flag for source selection. | |
| Both `--source prod` and `-s prod` | Support long and short forms. | ✓ |

**User's choice:** Support both.
**Notes:** Applies to all source-aware commands.

---

## JSON Output Envelope

| Option | Description | Selected |
|--------|-------------|----------|
| `ok/data/meta/warnings/error` envelope | Stable agent-friendly response shape with `format_version: "v1"`. | ✓ |
| Ad hoc per-command JSON | Each command returns only its data shape. | |

**User's choice:** Use the proposed stable envelope.
**Notes:** Error shape includes `code`, `message`, and `details`.

---

## Human Output

| Option | Description | Selected |
|--------|-------------|----------|
| Tables for lists, key-value for details | Readable default mode tailored to result shape. | ✓ |
| All key-value | Easy to copy but less suited for lists. | |
| JSON-like plain text | Close to machine output but less natural for humans. | |

**User's choice:** Tables for lists, key-value for details.
**Notes:** Human-readable mode remains default.

---

## Exit Codes

| Code | Meaning | Selected |
|------|---------|----------|
| `0` | success | ✓ |
| `1` | generic error | ✓ |
| `2` | usage or invalid args | ✓ |
| `3` | config error | ✓ |
| `4` | source not found or invalid source | ✓ |
| `5` | secret/env resolution error | ✓ |
| `6` | output/render error | ✓ |

**User's choice:** Use the proposed Phase 1 exit code strategy.
**Notes:** Database connection errors are deferred to Phase 2.

---

## the agent's Discretion

- Exact command package layout.
- Exact YAML library.
- Exact table renderer.
- Whether JSON mode is exposed as `--json`, `--format json`, or both.

## Deferred Ideas

- Database connection error categories.
- Actual database operations and query safety enforcement.
- MCP support.
