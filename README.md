# Gonversatin Engine

使用 Go 构建的 Agent Runtime。CLI 每次运行接收一条提示词，调用 Qwen，并将完整对话和工具调用记录追加到 PostgreSQL。

## 运行

准备 PostgreSQL、Go 1.25+ 和可调用工具的 Qwen 模型。设置 `DATABASE_URL`、`QWEN_BASE_URL` 和 `DASHSCOPE_API_KEY`。`QWEN_BASE_URL` 填写账号对应的兼容 API 基础地址，以 `/compatible-mode/v1` 结尾。`QWEN_MODEL` 默认使用 `qwen4-max`。

在空数据库上应用迁移，再发起一轮对话。以下是 PowerShell 示例。

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0001_init.sql
go run ./cmd/chat --prompt "请调用 multiply 计算 17 乘以 23"
go run ./cmd/chat --conversation 1 --prompt "刚才的乘积是多少？"
```

将 `1` 替换成首次命令写到 stderr 的会话 ID。stdout 输出最终回复。同一会话只能同时运行一轮。恢复时会按调用 ID 补齐上轮缺失的工具回执，说明执行结果未确认。

## 上下文预算

| 环境变量 | 默认值 |
| --- | ---: |
| `QWEN_CONTEXT_WINDOW` | 32768 |
| `QWEN_MAX_OUTPUT_TOKENS` | 2048 |
| `CONTEXT_COMPACT_THRESHOLD` | 24576 |
| `CONTEXT_COMPACT_TARGET` | 16384 |
| `CONTEXT_KEEP_RECENT_RUNS` | 2 |
| `CONTEXT_SUMMARY_OUTPUT_TOKENS` | 1024 |

本地按 UTF-8 字节和消息封装开销估算 Token。按实际 Qwen 模型校准预算。达到压缩阈值时按历史 Run 更新摘要，当前 Run 保留原文。模型输入的硬上限为窗口减去预留输出。

## 验证

运行 `go test ./...`。设置 `GONVERSATIN_TEST_DATABASE_URL` 时会额外运行 PostgreSQL 集成测试，在独立 schema 应用迁移并清理测试数据。
