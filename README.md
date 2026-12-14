# Gonversatin Engine

[简体中文](README.zh-CN.md) · [Documentation](docs/en/README.md) · [Agent loop](docs/en/runtime/agent-loop.md) · [Working context](docs/en/context/working-context.md)

A Go conversation engine. Each CLI invocation accepts one prompt and calls Qwen for tool requests or a final answer. PostgreSQL stores the conversation and tool records for future model requests.

## Quick start

Use Go 1.25+, PostgreSQL and a Qwen model with tool calling. From the project root, run `Copy-Item .env.example .env` and fill in `DATABASE_URL`, `QWEN_BASE_URL` and `DASHSCOPE_API_KEY`. The base URL ends in `/compatible-mode/v1`. `QWEN_MODEL` defaults to `qwen4-max`.

Process environment variables take precedence over the current directory’s `.env`, followed by built-in defaults. Set `$env:DATABASE_URL` separately for `psql` to point to the same database. Apply pending migrations in order.

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0001_init.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0002_short_term.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0003_preferences_and_plans.sql
go run ./cmd/chat --prompt "Use multiply to calculate 17 times 23"
go run ./cmd/chat --conversation 1 --prompt "What was the product?"
```

Replace `1` in the second chat command with the conversation ID printed to stderr by the first run. The final answer goes to stdout.

## Memory and plans

Each [Dreaming](docs/en/dreaming/dreaming.md) invocation processes one batch and exits. An external scheduler can run the short-term job more frequently. The last command adds a [plan](docs/en/context/memory.md) to conversation `1` that expires in seven days.

```powershell
go run ./cmd/dreaming --job short-term
go run ./cmd/dreaming --job preferences
go run ./cmd/plan --conversation 1 --key review --text "Organize materials for review" --expires "$( (Get-Date).AddDays(7).ToString('o') )"
```

Reuse the same conversation and `--key` to update a plan. Keep the text and expiry arguments and add `--status completed` or `--status cancelled` to close it.

## Context settings

| Environment variable | Default |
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

[Context budget](docs/en/context/context-budget.md) covers input limits and history selection. `CONTEXT_MEMORY_ENABLED=false` enables the legacy summary path, where `CONTEXT_COMPACT_THRESHOLD` and `CONTEXT_COMPACT_TARGET` apply. Enable `CONTEXT_METRICS_ENABLED` to log window coverage, provisional summary statistics and timing to stderr.

## Tests

Run `go test ./...`. Set `GONVERSATIN_TEST_DATABASE_URL` to include PostgreSQL integration tests. They apply migrations in an isolated schema and clean up test data.
