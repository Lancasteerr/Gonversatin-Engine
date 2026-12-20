# Gonversatin Engine

[English](README.md) · [中文文档](docs/zh-CN/README.md) · [Agent 运行循环](docs/zh-CN/runtime/agent-loop.md) · [工作上下文](docs/zh-CN/context/working-context.md)

用 Go 构建的对话引擎。每次运行 CLI 接收一条输入，通过 Qwen 调用工具或生成回复。PostgreSQL 保存对话与工具记录，供后续运行组装上下文。

## 快速开始

准备 Go 1.25+、PostgreSQL 和支持工具调用的 Qwen 模型。在项目根目录运行 `Copy-Item .env.example .env`，填写 `DATABASE_URL`、`QWEN_BASE_URL` 和 `DASHSCOPE_API_KEY`。基础地址以 `/compatible-mode/v1` 结尾。`QWEN_MODEL` 默认为 `qwen4-max`。

进程环境变量优先于当前目录的 `.env`，未配置的项使用代码默认值。为 `psql` 单独设置同一数据库的 `$env:DATABASE_URL`。按顺序执行尚未应用的迁移。

升级前停止旧版聊天和后台任务。迁移 0006 会永久删除旧偏好表及数据。共享快照从空树开始，不回填旧对话。原始消息、短期概要和外部计划保留。

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0001_init.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0002_short_term.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0003_preferences_and_plans.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0004_history_pages.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0005_shared_memory.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0006_retire_preferences.sql
go run ./cmd/chat --prompt "请调用 multiply 计算 17 乘以 23"
go run ./cmd/chat --conversation 1 --prompt "刚才的乘积是多少？"
```

第二条聊天命令中的 `1` 替换为首次运行写入 stderr 的会话 ID。stdout 输出最终回复。

## 记忆与计划

单账号模式下，所有会话共享用户快照。聊天结束时同步提炼记忆。运行 `snapshot` 后，新会话才能读取更新。将原有 `preferences` 调度改为 `snapshot`。

[Dreaming](docs/zh-CN/dreaming/dreaming.md) 每次处理一批后退出，可通过外部调度更频繁地运行短期作业。以下示例还为会话 `1` 写入一条七天后到期的[计划](docs/zh-CN/context/memory.md)。

```powershell
go run ./cmd/dreaming --job short-term
go run ./cmd/dreaming --job snapshot
go run ./cmd/plan --conversation 1 --key review --text "整理待审资料" --expires "$( (Get-Date).AddDays(7).ToString('o') )"
```

重复使用相同的会话和 `--key` 可更新计划。保留正文和到期时间，加上 `--status completed` 或 `--status cancelled` 可结束计划。

## 上下文配置

| 环境变量 | 默认值 |
| --- | ---: |
| `QWEN_CONTEXT_WINDOW` | 32768 |
| `QWEN_MAX_OUTPUT_TOKENS` | 2048 |
| `CONTEXT_RUNTIME_CONTEXT_ENABLED` | false |
| `CONTEXT_TIMEZONE` | UTC |
| `CONTEXT_SUMMARY_OUTPUT_TOKENS` | 1024 |

[上下文预算](docs/zh-CN/context/context-budget.md)按模型窗口分配。近期原文最多占 30%，概要占 20% 并可使用原文余量。聊天始终启用记忆，stderr 输出预算、临时概要统计和耗时。

## 验证

运行 `go test ./...`。设置 `GONVERSATIN_TEST_DATABASE_URL` 后还会运行 PostgreSQL 集成测试，在独立 schema 中应用迁移并清理测试数据。
