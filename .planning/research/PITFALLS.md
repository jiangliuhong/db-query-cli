# Pitfalls Research

## Common Failure Modes

| Pitfall | Warning Sign | Prevention | Phase |
|---------|--------------|------------|-------|
| Treating all SQL dialects as identical | Metadata commands work on one database and fail on another. | Define a dialect interface early and test each adapter separately. | 2 |
| Unsafe query execution | Agent can run mutation or administrative SQL. | Only allow single read-only statements; reject unclear SQL; enforce timeout and limit. | 2 |
| Leaking credentials | Errors or debug output include DSNs/passwords. | Redact source config and never print raw DSNs. | 1 |
| Unstable JSON shape | Agent prompts break after output changes. | Use a versioned response envelope and tests for JSON output. | 1 |
| Huge result sets | Agent receives too much data or query runs too long. | Default limit, max limit, timeout, and optional sample mode. | 2 |
| StarRocks treated as plain MySQL | Catalog/table metadata incomplete for StarRocks. | Start with MySQL-compatible basics, then add StarRocks-specific metadata where needed. | 4 |
| Local config accidentally overrides wrong source | Agent queries unexpected database. | Show selected source identity in output metadata and support `source get`. | 1 |

## Safety Defaults

- Default `query` limit should be small, such as 100 rows.
- Max result limit should be configurable but bounded.
- Timeout should default to seconds, not minutes.
- JSON error output should include a stable code, message, and safe details.
