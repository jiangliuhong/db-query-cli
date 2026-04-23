# Phase 1: CLI Foundation and Config - Research

**研究时间:** 2026-04-23
**领域:** Go CLI、YAML 配置、agent-friendly 输出契约、凭据脱敏
**置信度:** HIGH

<user_constraints>
## 用户约束（来自 CONTEXT.md）

### 锁定决策
- 配置文件使用 YAML。
- 全局配置路径为 `~/.db-query-cli-config`。
- 项目本地配置路径为命令执行目录下的 `.db-query-cli-config`。
- 配置支持多个命名数据源。
- 同名数据源由项目本地配置整体覆盖全局配置，不做字段级合并。
- 配置允许直接写密钥，也允许 `${ENV_NAME}` 环境变量引用。
- 所有 source-aware 命令支持 `--source <name>` 和 `-s <name>`。
- JSON 输出使用 `ok/data/meta/warnings/error` envelope，版本为 `format_version: "v1"`。
- human-readable 输出为默认模式；列表使用表格，详情使用 key-value。
- Phase 1 稳定退出码：`0` 成功，`1` 通用错误，`2` 用法错误，`3` 配置错误，`4` 数据源错误，`5` secret/env 解析错误，`6` 输出渲染错误。
- 密码、DSN、环境变量解析后的密钥值、URL userinfo 不得出现在 human 输出、JSON 输出、错误详情或日志中。

### the agent's Discretion
- Cobra 命令包结构和 internal 包命名。
- YAML 解析库。
- 表格渲染库。
- JSON 模式 flag 可以是 `--json`、`--format json`，或两者都支持。

### 延后事项（本阶段不研究/不计划）
- 数据库连接错误分类。
- 真实数据库操作、元数据查询和 SQL 安全执行。
- MCP 支持。
</user_constraints>

<architectural_responsibility_map>
## 架构责任映射

单体 CLI 工具，能力都在本地进程内完成。

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|--------------|----------------|-----------|
| 命令解析与 flag | CLI process | — | Cobra 负责命令树、参数解析、usage 输出。 |
| 配置加载与覆盖 | CLI process | Filesystem | 从 home 和 cwd 读取 YAML，按项目级优先级合并。 |
| secret/env 解析 | CLI process | Environment | CLI 负责解析 `${ENV_NAME}` 并控制错误码与脱敏。 |
| 输出 envelope | CLI process | stdout/stderr | CLI 统一控制 human 和 JSON 输出结构。 |
| 错误码 | CLI process | OS exit status | CLI 将领域错误映射到稳定退出码。 |
</architectural_responsibility_map>

<research_summary>
## 总结

Phase 1 应先建立很薄但稳定的 CLI 内核：Cobra command tree、统一错误类型、统一输出 envelope、YAML 配置加载、source 解析和 redaction。真实数据库连接不应在本阶段出现，否则会把 Phase 2 的驱动、dialect 和连接错误范围提前带入。

推荐使用 `github.com/spf13/cobra` 做命令树；使用 `go.yaml.in/yaml/v3` 解析 YAML；JSON 输出使用标准库 `encoding/json`；human table 可使用 `github.com/olekukonko/tablewriter`，详情输出用自有 key-value renderer 即可。

**Primary recommendation:** 先把 CLI contract 和 config contract 做成可测试的纯 Go 逻辑，再把后续数据库能力挂到这些稳定接口上。
</research_summary>

<standard_stack>
## 标准技术栈

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Go | 1.25 | CLI 实现语言 | 用户指定；稳定、跨平台、适合单二进制分发。 |
| `github.com/spf13/cobra` | v1.10.x | CLI command tree 和 flags | Go CLI 常用库，支持子命令、help、全局 flag。 |
| `go.yaml.in/yaml/v3` | v3.0.4 | YAML 解析 | 当前维护路径，API 与 `gopkg.in/yaml.v3` 兼容。 |
| `encoding/json` | Go stdlib | JSON envelope | 标准库稳定、无需额外依赖。 |

### Supporting

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `github.com/olekukonko/tablewriter` | v1.1.x | human-readable 表格 | 用于 `sources` 这类列表输出。 |
| `testing` | Go stdlib | 单元测试 | 配置覆盖、env 解析、redaction、JSON envelope、exit code 映射都应单测。 |

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `go.yaml.in/yaml/v3` | `gopkg.in/yaml.v3` | 老 import path 仍常见，但维护路径已迁移，优先用新路径。 |
| `tablewriter` | 手写 tabwriter | 标准库更少依赖；tablewriter 输出更易读。Phase 1 可接受小依赖。 |
| Cobra | 标准库 `flag` | `flag` 更轻，但子命令和 help/usage 会更容易手写变乱。 |

**安装建议：**

```bash
go mod init github.com/jiangliuhong/db-query-cli
go get github.com/spf13/cobra@v1.10.1
go get go.yaml.in/yaml/v3@v3.0.4
go get github.com/olekukonko/tablewriter@v1.1.1
```
</standard_stack>

<architecture_patterns>
## 架构模式

### 推荐项目结构

```text
cmd/db-query-cli/
└── main.go                 # 只调用 cmd.Execute()
internal/cmd/
├── root.go                 # root command、global flags、Execute()
└── source.go               # sources/source get 命令
internal/config/
├── config.go               # YAML model、LoadConfig、source override
├── secret.go               # ${ENV_NAME} 解析
└── redact.go               # redaction
internal/apperr/
└── errors.go               # ErrorCode、ExitCode、AppError
internal/output/
├── envelope.go             # JSON envelope
└── render.go               # human/json renderer
```

### Pattern 1: 领域错误集中映射

**What:** 所有可预期错误都返回 `*apperr.AppError`，包含 `Code`、`Message`、`Details`、`ExitCode`。  
**When to use:** config not found、YAML invalid、source missing、env missing、render failure。  
**Why:** 避免各 command 自己决定错误码和 JSON 错误结构。

### Pattern 2: renderer 接收结构化结果

**What:** command handler 返回 `output.Result{Data, Meta, Warnings}`，由 renderer 决定 human 或 JSON。  
**When to use:** `sources`、`source get`、后续 `tables/query` 命令。  
**Why:** 防止 command 逻辑散落 `fmt.Println`，保证 JSON 和 human 输出一致。

### Pattern 3: config loader 纯函数化

**What:** 把 `LoadFiles(globalPath, localPath)`、`Merge(global, local)`、`ResolveSecrets(config, envLookup)` 拆开测试。  
**When to use:** Phase 1 config 实现。  
**Why:** 不依赖真实 home/cwd/env 的测试更稳定。

### Anti-Patterns to Avoid

- **在命令 handler 中直接打印:** 会破坏 JSON contract，也难以测试错误输出。
- **字段级 source merge:** 用户已明确选择整体覆盖，字段级合并会制造隐式继承和 secret 泄露风险。
- **打印原始 config/DSN:** 即使是错误详情也不能包含 raw secret。
- **Phase 1 引入数据库驱动:** 本阶段只做 source 配置和输出契约；数据库连接属于 Phase 2。
</architecture_patterns>

<dont_hand_roll>
## 不要手写

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| CLI 子命令和 help | 自己解析 `os.Args` | Cobra | 子命令、flag、usage 和错误处理已有成熟实现。 |
| YAML parser | 自己切字符串解析 | `go.yaml.in/yaml/v3` | YAML 语义复杂，手写容易误读。 |
| JSON encoding | 手拼字符串 | `encoding/json` | 避免 escaping 和字段遗漏。 |

**关键点:** 需要手写的是项目自己的 contract、redaction 和错误分类，不是通用 CLI/YAML/JSON 基础设施。
</dont_hand_roll>

<common_pitfalls>
## 常见坑

### Pitfall 1: secret 泄露在错误里
**问题:** YAML 解析、source inspect 或 DSN 构造失败时把原始值打出来。  
**原因:** 直接使用 `%+v` 打印结构体或 error wrapping 包含 raw input。  
**避免:** redacted view 独立于 raw config；AppError details 只放 safe fields。  
**预警:** 测试里能 grep 到 `secret`、`password`、`mysql://user:pass@`。

### Pitfall 2: JSON envelope 不稳定
**问题:** 每个命令 JSON 结构不同，agent 难以解析。  
**原因:** 各 command 自己 marshal 数据。  
**避免:** 单一 `output.Envelope` 类型，所有 JSON 输出都走同一个 renderer。  
**预警:** 测试需要针对多个命令写不同 envelope 断言。

### Pitfall 3: config precedence 不可解释
**问题:** 同名 source 到底来自 global 还是 local 不清楚。  
**原因:** 合并逻辑没有记录 origin。  
**避免:** resolved source 带 `origin: "global"|"local"`，`sources` 输出展示 origin。  
**预警:** `sources` 命令无法说明项目覆盖了哪个 source。

### Pitfall 4: 测试依赖真实 home/env
**问题:** CI 或不同机器测试结果不一致。  
**原因:** 直接在测试中调用真实 `os.UserHomeDir()` 和真实 env。  
**避免:** config loader 注入 paths 和 env lookup，CLI 层才读取 home/cwd/env。  
**预警:** 测试需要用户机器上存在 `~/.db-query-cli-config`。
</common_pitfalls>

<code_examples>
## 代码模式示例

### JSON envelope 类型

```go
type Envelope struct {
    OK       bool            `json:"ok"`
    Data     any             `json:"data"`
    Meta     map[string]any  `json:"meta"`
    Warnings []string        `json:"warnings"`
    Error    *ErrorPayload   `json:"error"`
}
```

### AppError 类型

```go
type Code string

const (
    CodeConfigNotFound Code = "CONFIG_NOT_FOUND"
    CodeSourceNotFound Code = "SOURCE_NOT_FOUND"
    CodeSecretMissing  Code = "SECRET_MISSING"
)

type AppError struct {
    Code     Code
    Message  string
    Details  map[string]string
    ExitCode int
}
```

### Source 覆盖规则

```go
func MergeSources(global, local map[string]Source) map[string]ResolvedSource {
    out := make(map[string]ResolvedSource, len(global)+len(local))
    for name, source := range global {
        out[name] = ResolvedSource{Name: name, Source: source, Origin: "global"}
    }
    for name, source := range local {
        out[name] = ResolvedSource{Name: name, Source: source, Origin: "local"}
    }
    return out
}
```
</code_examples>

<sota_updates>
## 2024-2026 相关更新

| Old Approach | Current Approach | Impact |
|--------------|------------------|--------|
| `gopkg.in/yaml.v3` | `go.yaml.in/yaml/v3` | 新路径是当前维护入口，API 兼容旧 v3。 |
| ad hoc CLI JSON | 稳定 envelope + format version | 更适合 AI agent 和脚本长期解析。 |
| source config 直接打印 | redacted projection | agent 场景下必须默认防泄露。 |
</sota_updates>

<open_questions>
## 未决问题

1. **module path 是否使用 GitHub 当前路径**
   - 已知：仓库路径是 `/opt/workspace/github/db-query-cli`，项目名是 `db-query-cli`。
   - 不确定：最终远程 module path。
   - 建议：Phase 1 先使用 `github.com/jiangliuhong/db-query-cli`，后续如远程路径不同再整体替换。

2. **JSON flag 是否同时支持 `--json` 和 `--format json`**
   - 已知：用户要求 JSON mode 易于 agent 调用。
   - 不确定：是否需要两个 flag。
   - 建议：Phase 1 同时支持两者，`--json` 作为快捷方式，`--format human|json` 作为可扩展形式。
</open_questions>

<sources>
## Sources

### Primary
- Go 1.25 `os` package docs — `os.UserHomeDir`、`os.WriteFile` 等文件/环境基础能力。
- Cobra GitHub releases / pkg.go.dev — v1.10.x CLI framework。
- `go.yaml.in/yaml/v3` pkg.go.dev — 当前 YAML v3 维护路径。
- `github.com/olekukonko/tablewriter` GitHub/pkg.go.dev — Go table renderer。
- `.planning/PROJECT.md`、`.planning/REQUIREMENTS.md`、`.planning/ROADMAP.md`、`.planning/phases/01-cli-foundation-and-config/01-CONTEXT.md`。
</sources>

<metadata>
## Metadata

**Research scope:**
- Core technology: Go 1.25 CLI foundation
- Ecosystem: Cobra, YAML v3, JSON stdlib, tablewriter
- Patterns: config precedence, redaction, output envelope, exit code mapping
- Pitfalls: secret leakage, unstable JSON, source override ambiguity

**Confidence breakdown:**
- Standard stack: HIGH — libraries are established and current docs were checked.
- Architecture: HIGH — phase is greenfield and scope is constrained.
- Pitfalls: HIGH — agent-safe CLI tools commonly fail around redaction and stable output.
- Code examples: MEDIUM — examples are planning patterns, not compiled code yet.
</metadata>
