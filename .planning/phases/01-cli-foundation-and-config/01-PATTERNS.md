# Phase 1: CLI Foundation and Config - Pattern Map

**Created:** 2026-04-23
**Status:** Ready for planning

## Context

当前仓库是 greenfield，没有可复用 Go 源码、组件、hooks 或已有 CLI 模式。Phase 1 应建立项目最早的结构和约定。

## Files to Create

| File | Role | Closest Existing Analog | Notes |
|------|------|--------------------------|-------|
| `go.mod` | Go module definition | None | 使用 Go 1.25，声明 Cobra/YAML/tablewriter 依赖。 |
| `cmd/db-query-cli/main.go` | CLI binary entrypoint | None | 只调用 `internal/cmd.Execute()`。 |
| `internal/cmd/root.go` | Cobra root command and global flags | None | 定义 `--source/-s`、`--format`、`--json`。 |
| `internal/cmd/source.go` | `sources` and `source get` commands | None | Phase 1 的 user-facing command surface。 |
| `internal/config/config.go` | YAML model, load, merge, validation | None | 实现 global/local whole-source override。 |
| `internal/config/secret.go` | `${ENV_NAME}` resolution | None | env lookup 应可注入以便测试。 |
| `internal/config/redact.go` | redacted source projection | None | 防止 secret 出现在输出和错误中。 |
| `internal/apperr/errors.go` | stable error codes and exit codes | None | 统一 `CONFIG_NOT_FOUND` 等错误。 |
| `internal/output/envelope.go` | JSON envelope types | None | `ok/data/meta/warnings/error`。 |
| `internal/output/render.go` | human/json rendering | None | human list 用 table，detail 用 key-value。 |
| `internal/*/*_test.go` | unit tests | None | 覆盖 config precedence、secret、redaction、JSON、exit code。 |
| `README.md` | CLI usage and config docs | Existing minimal file | 扩展现有 README。 |

## Established Patterns

None yet. The first implementation should establish these conventions:

- `cmd/<binary>/main.go` contains no business logic.
- `internal/cmd` wires CLI commands to pure internal packages.
- command handlers return structured results/errors; they do not call `fmt.Println` directly except through renderer.
- config package exposes testable pure functions before filesystem wrappers.
- all secrets have raw and redacted representations; only redacted representation may leave config internals.

## Integration Points

- `AGENTS.md` constrains stack and safety decisions.
- `.planning/phases/01-cli-foundation-and-config/01-CONTEXT.md` locks user decisions.
- `.planning/phases/01-cli-foundation-and-config/01-RESEARCH.md` provides implementation research.

## Pattern Risks

- Because there is no existing code, the first plan must avoid over-abstracting. Only introduce packages that match Phase 1 responsibilities.
- Avoid adding database packages in Phase 1 even though future phases need them.
- Avoid writing docs before command contracts are represented in code/tests.
