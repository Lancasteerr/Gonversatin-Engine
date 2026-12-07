# Gonversatin Engine

使用 Go 构建的 Agent Runtime。CLI 每次运行接收一条提示词，调用 Qwen，并将完整对话和工具调用记录追加到 PostgreSQL。

## 运行

准备 PostgreSQL、Go 1.25+ 和可调用工具的 Qwen 模型。首次配置时，在项目目录执行 `Copy-Item .env.example .env`，然后填写 `DATABASE_URL`、`QWEN_BASE_URL` 和 `DASHSCOPE_API_KEY`。`QWEN_BASE_URL` 填写账号对应的兼容 API 基础地址，以 `/compatible-mode/v1` 结尾。

CLI 从当前工作目录读取 `.env`，优先级为 **进程环境 > `.env` > 代码默认值**。也可以直接通过进程环境传入配置。`QWEN_MODEL` 默认使用 `qwen4-max`。

按顺序应用数据库迁移，再发起一轮对话。`psql` 需要单独在 PowerShell 中设置与 `.env` 一致的 `$env:DATABASE_URL`。已有数据库从尚未应用的迁移开始。

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0001_init.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0002_short_term.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0003_preferences_and_plans.sql
go run ./cmd/chat --prompt "请调用 multiply 计算 17 乘以 23"
go run ./cmd/chat --conversation 1 --prompt "刚才的乘积是多少？"
```

将 `1` 替换成首次命令写到 stderr 的会话 ID。stdout 输出最终回复。同一会话只能同时运行一轮。恢复时会按调用 ID 补齐上轮缺失的工具回执，说明执行结果未确认。

## 近期上下文与 Dreaming

每次推理重新组装最近两个完整历史 Run、当前 Run 和短期概要。短期概要默认覆盖最近 48 条用户消息和最终回复，按 `run_id` 跳过已带原文的轮次。概要落后时，每个聊天 Run 最多请求一次有界的临时压缩。临时概要写入独立表供下一轮复用，所有游标由 Dreaming 更新。

Dreaming 的两个作业各自从原文读取，短期作业覆盖临时概要，长期作业维护用户偏好。每次命令处理一批并退出。通过外部调度分别运行，建议短期作业比偏好作业更频繁。已有会话可先运行短期作业回填，再启用新路径。需要保留旧路径时设置 `CONTEXT_MEMORY_ENABLED=false`。

```powershell
go run ./cmd/dreaming --job short-term
go run ./cmd/dreaming --job preferences
go run ./cmd/plan --conversation 1 --key review --text "整理待审资料" --expires "2026-12-31T20:00:00+08:00"
```

计划按 `active` 状态和到期时间参与组装。重复提供同一会话与 `--key` 会更新计划，可用 `--status completed` 或 `--status cancelled` 结束。运行时尾注启用后只发送到模型请求的末尾。

## 上下文预算

| 环境变量 | 默认值 |
| --- | ---: |
| `QWEN_CONTEXT_WINDOW` | 32768 |
| `QWEN_MAX_OUTPUT_TOKENS` | 2048 |
| `CONTEXT_MEMORY_ENABLED` | true |
| `CONTEXT_SHORT_TERM_MESSAGES` | 48 |
| `CONTEXT_SHORT_TERM_TOKENS` | 2400 |
| `CONTEXT_RUNTIME_CONTEXT_ENABLED` | false |
| `CONTEXT_TIMEZONE` | UTC |
| `CONTEXT_METRICS_ENABLED` | false |
| `CONTEXT_COMPACT_THRESHOLD` | 24576 |
| `CONTEXT_COMPACT_TARGET` | 16384 |
| `CONTEXT_KEEP_RECENT_RUNS` | 2 |
| `CONTEXT_SUMMARY_OUTPUT_TOKENS` | 1024 |

本地按 UTF-8 字节和消息封装开销估算 Token。模型输入的硬上限为窗口减去预留输出。CLI 默认限制用户输入为 4096 字节，单个工具参数和结果各 1024 字节，每批最多 4 个工具调用，单轮累计预算为 8000。工具结果超限时返回有界错误回执，执行状态仍按实际结果记录。`CONTEXT_COMPACT_THRESHOLD` 和 `CONTEXT_COMPACT_TARGET` 适用于旧摘要路径。开启诊断后，stderr 会记录窗口覆盖、临时概要统计和本轮耗时。

## 验证

运行 `go test ./...`。设置 `GONVERSATIN_TEST_DATABASE_URL` 时会额外运行 PostgreSQL 集成测试，在独立 schema 应用迁移并清理测试数据。
