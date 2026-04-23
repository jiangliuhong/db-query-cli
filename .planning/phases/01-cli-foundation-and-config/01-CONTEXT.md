# Phase 1: CLI Foundation and Config - Context

**Gathered:** 2026-04-23
**Status:** Ready for planning

<domain>
## Phase Boundary

Phase 1 delivers the Go CLI foundation, YAML configuration loading, source selection, stable output contracts, stable configuration-related errors, and credential redaction. This phase does not implement real database connections, metadata queries, SQL execution, or SQL safety enforcement; those begin in later phases.

</domain>

<decisions>
## Implementation Decisions

### Configuration Files
- **D-01:** Configuration uses YAML.
- **D-02:** The global config path is `~/.db-query-cli-config`.
- **D-03:** The project-local config path is `.db-query-cli-config` in the command execution directory.
- **D-04:** Config supports multiple named data sources.
- **D-05:** When global and project config define the same source name, the project-local source replaces the entire global source. No field-level merge.

### Secret Handling in Config
- **D-06:** YAML config supports direct secret values and environment variable references such as `${ENV_NAME}`.
- **D-07:** Documentation and examples should prefer environment variable references, but direct values are allowed.

### CLI Shape
- **D-08:** Every source-aware command supports `--source <name>`.
- **D-09:** Every source-aware command also supports the short form `-s <name>`.
- **D-10:** JSON output is opt-in through a stable flag such as `--format json` or `--json`; default output remains human-readable.

### JSON Output Contract
- **D-11:** JSON output uses a stable envelope with `ok`, `data`, `meta`, `warnings`, and `error`.
- **D-12:** Successful JSON responses include source metadata when applicable, including `source`, `source_type`, and `format_version`.
- **D-13:** Error JSON responses set `ok: false`, `data: null`, and include an `error` object with `code`, `message`, and `details`.
- **D-14:** JSON output format starts at `format_version: "v1"`.

Example success envelope:

```json
{
  "ok": true,
  "data": {},
  "meta": {
    "source": "prod",
    "source_type": "mysql",
    "format_version": "v1"
  },
  "warnings": [],
  "error": null
}
```

Example error envelope:

```json
{
  "ok": false,
  "data": null,
  "meta": {
    "format_version": "v1"
  },
  "warnings": [],
  "error": {
    "code": "CONFIG_NOT_FOUND",
    "message": "config file not found",
    "details": {}
  }
}
```

### Human-Readable Output
- **D-15:** Human-readable output is the default.
- **D-16:** List-style results should use tables.
- **D-17:** Detail-style results should use key-value formatting.

### Errors and Exit Codes
- **D-18:** Phase 1 defines stable exit codes for CLI/config/output failures.
- **D-19:** Exit code `0` means success.
- **D-20:** Exit code `1` means generic error.
- **D-21:** Exit code `2` means usage or invalid arguments.
- **D-22:** Exit code `3` means config error.
- **D-23:** Exit code `4` means source not found or invalid source.
- **D-24:** Exit code `5` means secret or environment variable resolution error.
- **D-25:** Exit code `6` means output or render error.
- **D-26:** Database connection errors are deferred to Phase 2.

### Credential Redaction
- **D-27:** Passwords, DSNs, environment-derived secret values, and URL userinfo must not be printed in human output, JSON output, error details, or logs.
- **D-28:** Redacted source inspection should show enough non-secret connection identity to confirm the selected source without revealing credentials.

### the agent's Discretion
- Exact Cobra command package layout and internal package names.
- Exact YAML parser selection, as long as the config format is YAML and errors are clear.
- Exact table renderer, as long as default output is readable and deterministic.
- Whether to support both `--json` and `--format json`, or only one primary flag plus alias, as long as JSON mode is easy for agents to request.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Project Planning
- `.planning/PROJECT.md` — Project vision, constraints, and locked global decisions.
- `.planning/REQUIREMENTS.md` — Phase 1 requirements: CONF-01..05, CLI-01..05, SAFE-06.
- `.planning/ROADMAP.md` — Phase 1 boundary and success criteria.
- `.planning/research/STACK.md` — Recommended Go CLI stack.
- `.planning/research/ARCHITECTURE.md` — Suggested component boundaries.
- `.planning/research/PITFALLS.md` — Phase risks around secret leakage and output stability.

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- None. The repository is greenfield and currently has no Go source tree.

### Established Patterns
- None yet. Phase 1 should establish the initial `cmd/` and `internal/` layout.

### Integration Points
- Root `README.md` will later document install/config usage.
- `AGENTS.md` captures project-level implementation constraints for agent sessions.

</code_context>

<specifics>
## Specific Ideas

- The CLI is built for AI agents invoked through a skill, so JSON output should be stable enough for prompts and parsers to rely on.
- Human-readable output remains the default because local debugging and manual inspection still matter.
- Project-local config should be a simple override mechanism, not a partial merge system.

</specifics>

<deferred>
## Deferred Ideas

- Database connection error categories belong in Phase 2.
- Real database commands, metadata queries, and SQL safety enforcement belong in Phase 2 or later.
- MCP support remains out of scope for v1.

</deferred>

---

*Phase: 01-cli-foundation-and-config*
*Context gathered: 2026-04-23*
