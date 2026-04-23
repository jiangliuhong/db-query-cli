# Phase 1: CLI Foundation and Config - Context

**收集时间:** 2026-04-23
**状态:** Ready for planning

<domain>
## 阶段边界

Phase 1 交付 Go CLI 基础框架、YAML 配置加载、数据源选择、稳定输出契约、配置相关错误结构，以及凭据脱敏能力。本阶段不实现真实数据库连接、元数据查询、SQL 执行或 SQL 安全校验；这些内容从后续阶段开始。

</domain>

<decisions>
## 实现决策

### 配置文件
- **D-01:** 配置文件使用 YAML 格式。
- **D-02:** 全局配置路径为 `~/.db-query-cli-config`。
- **D-03:** 项目本地配置路径为命令执行目录下的 `.db-query-cli-config`。
- **D-04:** 配置支持多个命名数据源。
- **D-05:** 当全局配置和项目配置存在同名数据源时，项目本地数据源整体覆盖全局数据源，不做字段级合并。

### 配置中的密钥处理
- **D-06:** YAML 配置支持直接写入密钥值，也支持 `${ENV_NAME}` 形式的环境变量引用。
- **D-07:** 文档和示例应优先展示环境变量引用方式，但允许直接写入值。

### CLI 形状
- **D-08:** 所有需要数据源的命令都支持 `--source <name>`。
- **D-09:** 所有需要数据源的命令也支持短参数 `-s <name>`。
- **D-10:** JSON 输出通过稳定 flag 显式启用，例如 `--format json` 或 `--json`；默认输出保持 human-readable。

### JSON 输出契约
- **D-11:** JSON 输出使用稳定 envelope，包含 `ok`、`data`、`meta`、`warnings`、`error`。
- **D-12:** 成功响应在适用时包含数据源元信息，包括 `source`、`source_type`、`format_version`。
- **D-13:** 错误响应设置 `ok: false`、`data: null`，并包含带有 `code`、`message`、`details` 的 `error` 对象。
- **D-14:** JSON 输出格式版本从 `format_version: "v1"` 开始。

成功响应示例：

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

错误响应示例：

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

### Human-Readable 输出
- **D-15:** human-readable 输出是默认模式。
- **D-16:** 列表类结果应使用表格展示。
- **D-17:** 详情类结果应使用 key-value 格式展示。

### 错误和退出码
- **D-18:** Phase 1 定义 CLI、配置、输出渲染相关失败的稳定退出码。
- **D-19:** 退出码 `0` 表示成功。
- **D-20:** 退出码 `1` 表示通用错误。
- **D-21:** 退出码 `2` 表示用法错误或参数非法。
- **D-22:** 退出码 `3` 表示配置错误。
- **D-23:** 退出码 `4` 表示数据源不存在或数据源配置非法。
- **D-24:** 退出码 `5` 表示密钥或环境变量解析错误。
- **D-25:** 退出码 `6` 表示输出或渲染错误。
- **D-26:** 数据库连接错误留到 Phase 2 定义。

### 凭据脱敏
- **D-27:** 密码、DSN、从环境变量解析出的密钥值、URL userinfo 都不能出现在 human 输出、JSON 输出、错误详情或日志中。
- **D-28:** 脱敏后的数据源详情应展示足够的非敏感连接身份信息，方便确认当前选择的数据源，但不能泄露凭据。

### the agent's Discretion
- Cobra 命令包结构和 internal 包命名由实现阶段决定。
- YAML 解析库由实现阶段选择，只要配置格式为 YAML 且错误清晰即可。
- 表格渲染库由实现阶段选择，只要默认输出可读、确定、易测试即可。
- JSON 模式可以支持 `--json`、`--format json`，或一个主 flag 加别名；要求是 agent 容易调用。

</decisions>

<canonical_refs>
## 规范参考

**下游 research/planning/implementation agent 在规划或实现前必须阅读这些文件。**

### 项目规划
- `.planning/PROJECT.md` — 项目愿景、约束和全局锁定决策。
- `.planning/REQUIREMENTS.md` — Phase 1 需求：CONF-01..05、CLI-01..05、SAFE-06。
- `.planning/ROADMAP.md` — Phase 1 阶段边界和成功标准。
- `.planning/research/STACK.md` — 推荐的 Go CLI 技术栈。
- `.planning/research/ARCHITECTURE.md` — 建议的组件边界。
- `.planning/research/PITFALLS.md` — 凭据泄露、输出稳定性等阶段风险。

</canonical_refs>

<code_context>
## 现有代码洞察

### 可复用资产
- 暂无。当前仓库是 greenfield，还没有 Go 源码树。

### 已建立模式
- 暂无。Phase 1 应建立初始 `cmd/` 和 `internal/` 目录结构。

### 集成点
- 根目录 `README.md` 后续会记录安装、配置和使用方式。
- `AGENTS.md` 记录项目级实现约束，供 agent 会话读取。

</code_context>

<specifics>
## 具体想法

- CLI 面向通过 skill 调用的 AI agent，因此 JSON 输出必须足够稳定，能被 prompt 和解析器依赖。
- human-readable 输出仍然作为默认模式，因为本地调试和人工检查仍然重要。
- 项目本地配置应作为简单、可预测的覆盖机制，而不是字段级合并系统。

</specifics>

<deferred>
## 延后事项

- 数据库连接错误分类留到 Phase 2。
- 真实数据库命令、元数据查询和 SQL 安全执行留到 Phase 2 或后续阶段。
- MCP 支持继续保持 v1 范围外。

</deferred>

---

*Phase: 01-cli-foundation-and-config*
*Context gathered: 2026-04-23*
