# Phase 1: CLI Foundation and Config - Discussion Log

> **仅作为审计记录。** 不要把本文件作为 planning、research 或 execution agent 的输入。
> 决策已经记录在 CONTEXT.md 中；本日志只保留讨论过的选项和取舍。

**日期:** 2026-04-23
**阶段:** 1-CLI Foundation and Config
**讨论范围:** 配置文件、数据源覆盖规则、密钥处理、CLI 数据源 flag、JSON envelope、human 输出、退出码

---

## 配置文件

| 选项 | 描述 | 是否选择 |
|------|------|----------|
| YAML config | `~/.db-query-cli-config` 和项目 `.db-query-cli-config` 都使用 YAML。 | ✓ |
| Other formats | TOML 或 JSON 是规划研究阶段考虑过的替代方案。 | |

**用户选择:** YAML config。
**备注:** 配置全局存放在 `~/.db-query-cli-config`，项目本地配置存放为当前项目的 `.db-query-cli-config`。支持多个数据源。

---

## 数据源覆盖规则

| 选项 | 描述 | 是否选择 |
|------|------|----------|
| Entire source override | 如果全局和项目配置定义了同名 source，项目 source 整体替换全局 source。 | ✓ |
| Field-level merge | 项目 source 只覆盖它显式写出的字段。 | |
| Error on duplicate | 同名 source 视为配置错误。 | |

**用户选择:** Entire source override。
**备注:** 这种规则对 agent 使用更简单、更可预测。

---

## 密钥处理

| 选项 | 描述 | 是否选择 |
|------|------|----------|
| Direct values plus `${ENV_NAME}` | 允许直接写密钥，也允许引用环境变量。 | ✓ |
| Env vars only | 所有密钥都必须来自环境变量。 | |
| Both, examples only env | 允许两者，但示例只展示环境变量方式。 | |

**用户选择:** Direct values plus `${ENV_NAME}`。
**备注:** 文档应继续引导用户在项目配置中优先使用环境变量引用。

---

## CLI 数据源选择

| 选项 | 描述 | 是否选择 |
|------|------|----------|
| `--source prod` only | 只支持长参数选择数据源。 | |
| `-s prod` only | 只支持短参数选择数据源。 | |
| Both `--source prod` and `-s prod` | 同时支持长参数和短参数。 | ✓ |

**用户选择:** 同时支持两者。
**备注:** 适用于所有需要数据源的命令。

---

## JSON 输出 Envelope

| 选项 | 描述 | 是否选择 |
|------|------|----------|
| `ok/data/meta/warnings/error` envelope | 使用稳定、适合 agent 解析的响应结构，并带 `format_version: "v1"`。 | ✓ |
| Ad hoc per-command JSON | 每个命令只返回自己的数据结构。 | |

**用户选择:** 使用提议的稳定 envelope。
**备注:** 错误结构包含 `code`、`message`、`details`。

---

## Human 输出

| 选项 | 描述 | 是否选择 |
|------|------|----------|
| Tables for lists, key-value for details | 列表用表格，详情用 key-value，按结果类型选择最可读形式。 | ✓ |
| All key-value | 都使用 key-value，便于复制，但不适合列表。 | |
| JSON-like plain text | 接近机器输出，但对人类阅读不自然。 | |

**用户选择:** 列表用表格，详情用 key-value。
**备注:** human-readable 模式保持默认。

---

## 退出码

| Code | 含义 | 是否选择 |
|------|------|----------|
| `0` | 成功 | ✓ |
| `1` | 通用错误 | ✓ |
| `2` | 用法错误或参数非法 | ✓ |
| `3` | 配置错误 | ✓ |
| `4` | 数据源不存在或数据源非法 | ✓ |
| `5` | 密钥或环境变量解析错误 | ✓ |
| `6` | 输出或渲染错误 | ✓ |

**用户选择:** 使用提议的 Phase 1 退出码策略。
**备注:** 数据库连接错误留到 Phase 2 定义。

---

## the agent's Discretion

- 具体命令包结构。
- 具体 YAML 库。
- 具体表格渲染库。
- JSON 模式暴露为 `--json`、`--format json`，或两者都支持。

## 延后事项

- 数据库连接错误分类。
- 真实数据库操作和查询安全执行。
- MCP 支持。
