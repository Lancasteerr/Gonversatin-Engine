# Gonversatin Engine

[English](README.md) · [中文文档](docs/zh-CN/README.md) · [Agent 运行循环](docs/zh-CN/runtime/agent-loop.md) · [工作上下文](docs/zh-CN/context/working-context.md)

用 Go 构建的对话引擎。支持命令行和本地 [Web API](docs/zh-CN/web/api.md)，通过 Qwen 调用工具或生成回复。PostgreSQL 保存对话与工具记录，供后续运行组装上下文。

## 快速开始

准备 Go 1.25+、PostgreSQL 和能同时使用工具调用和严格 JSON Schema 的 Qwen 模型。在项目根目录运行 `Copy-Item .env.example .env`，填写 `DATABASE_URL`、`QWEN_BASE_URL` 和 `DASHSCOPE_API_KEY`。基础地址以 `/compatible-mode/v1` 结尾。`QWEN_MODEL` 默认为 `qwen4-max`。

上线前请按[模型兼容性检查](docs/zh-CN/runtime/agent-loop.md#模型兼容性检查)验证实际端点。默认开启低强度思考。实测关闭思考时，`qwen4-max` 在带工具的请求中可能跳过工具或在 JSON 后附加代码围栏，导致聊天或快照整理失败。

进程环境变量优先于当前目录的 `.env`，未配置的项使用代码默认值。为 `psql` 单独设置同一数据库的 `$env:DATABASE_URL`。按顺序执行尚未应用的迁移。

升级前停止旧版聊天和后台任务，停用对旧版 `plan` 命令的调用。迁移 0006 永久删除旧偏好表。**迁移 0007 永久删除会话计划表及全部记录**，不导出数据，也不导入共享快照。原始消息、短期概要、记忆和已发布的快照均保留。

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0001_init.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0002_short_term.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0003_preferences_and_plans.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0004_history_pages.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0005_shared_memory.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0006_retire_preferences.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0007_retire_plans.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0008_dolls.sql
go run ./cmd/chat --prompt "请调用 multiply 计算 17 乘以 23"
go run ./cmd/chat --conversation 1 --prompt "刚才的乘积是多少？"
```

第二条聊天命令中的 `1` 替换为首次运行写入 stderr 的会话 ID。stdout 输出最终回复。

## 本地 Web 服务

完成上述配置和迁移后运行 `go run ./cmd/web`，再访问 [健康检查](http://127.0.0.1:8080/health)。默认只监听本机，不提供登录或前端页面。CLI 与 Web 可用同一普通会话 ID 续聊。

迁移 0008 保留已有普通对话。Web 首次启动时自动创建唯一的 [Violet 对话入口](docs/zh-CN/web/api.md#violet)，后续启动沿用原绑定。重置会切换到新会话，旧对话仅供数据库审计。账号级长期记忆仍然共享。

[接口说明与 PowerShell 联调示例](docs/zh-CN/web/api.md) · [V1 功能范围](docs/zh-CN/web/v1-capabilities.md)

## 记忆

单账号模式下，所有会话共享[用户快照](docs/zh-CN/context/memory.md)。首次创建快照时从空树开始，不回填旧对话。聊天结束时同步提炼记忆。运行 `snapshot` 后，新会话才能读取更新。将原有 `preferences` 调度改为 `snapshot`。

运行 `go run ./cmd/web` 时，[Dreaming](docs/zh-CN/dreaming/dreaming.md) 自动启动。它立即检查一次，之后默认每轮结束 30 秒再检查短期概要，2 分钟再检查新增记忆。没有待处理数据时不调用模型。普通 `cmd/chat` 不启动后台服务。

只使用 CLI 时，可另开终端运行 `go run ./cmd/dreaming --once=false --job all`。手动处理一批后退出仍使用以下命令。

```powershell
go run ./cmd/dreaming --job short-term
go run ./cmd/dreaming --job snapshot
```

## 模型和上下文配置

| 环境变量 | 默认值 |
| --- | ---: |
| `QWEN_ENABLE_THINKING` | `true` |
| `QWEN_REASONING_EFFORT` | `low` |
| `QWEN_CONTEXT_WINDOW` | 32768 |
| `QWEN_MAX_OUTPUT_TOKENS` | 2048 |
| `CONTEXT_RUNTIME_CONTEXT_ENABLED` | false |
| `CONTEXT_TIMEZONE` | UTC |
| `CONTEXT_SUMMARY_OUTPUT_TOKENS` | 1024 |

聊天、短期概要和快照整理共用思考配置。`QWEN_REASONING_EFFORT` 可选 `minimal`、`low`、`medium`、`high`、`xhigh`、`max`，实际档位取决于模型。设置 `QWEN_ENABLE_THINKING=false` 时忽略强度并省略请求中的 `reasoning_effort`。修改配置后重启常驻进程。

[上下文预算](docs/zh-CN/context/context-budget.md)按模型窗口分配。近期原文最多占 30%，概要占 20% 并可使用原文余量。聊天始终启用记忆，CLI 的 stderr 输出预算、临时概要统计和耗时。

## 验证

运行 `go test ./...`。设置 `GONVERSATIN_TEST_DATABASE_URL` 后还会运行 PostgreSQL 集成测试，在独立 schema 中应用迁移并清理测试数据。
