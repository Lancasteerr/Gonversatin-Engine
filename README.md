# Gonversatin Engine

[简体中文](README.zh-CN.md) · [Documentation](docs/en/README.md) · [Agent loop](docs/en/runtime/agent-loop.md) · [Working context](docs/en/context/working-context.md)

A Go conversation engine. Each CLI invocation accepts one prompt and calls Qwen for tool requests or a final answer. PostgreSQL stores the conversation and tool records for future model requests.

## Quick start

Use Go 1.25+, PostgreSQL and a Qwen model with tool calling. From the project root, run `Copy-Item .env.example .env` and fill in `DATABASE_URL`, `QWEN_BASE_URL` and `DASHSCOPE_API_KEY`. The base URL ends in `/compatible-mode/v1`. `QWEN_MODEL` defaults to `qwen4-max`.

Process environment variables take precedence over the current directory’s `.env`, followed by built-in defaults. Set `$env:DATABASE_URL` separately for `psql` to point to the same database. Apply pending migrations in order.

Stop older chat and background processes before upgrading. Migration 0006 permanently drops the old preference table and its data. The shared snapshot starts empty. Existing messages, summaries and plans stay intact. No history is imported.

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0001_init.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0002_short_term.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0003_preferences_and_plans.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0004_history_pages.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0005_shared_memory.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0006_retire_preferences.sql
go run ./cmd/chat --prompt "Use multiply to calculate 17 times 23"
go run ./cmd/chat --conversation 1 --prompt "What was the product?"
```

Replace `1` in the second chat command with the conversation ID printed to stderr by the first run. The final answer goes to stdout.

## Memory and plans

All conversations share one account snapshot. Chat captures memories with the final reply. Other conversations see the changes after the next successful `snapshot` job. Replace any scheduled `preferences` command with `snapshot`.

Each [Dreaming](docs/en/dreaming/dreaming.md) invocation processes one batch and exits. An external scheduler can run the short-term job more frequently. The last command adds a [plan](docs/en/context/memory.md) to conversation `1` that expires in seven days.

```powershell
go run ./cmd/dreaming --job short-term
go run ./cmd/dreaming --job snapshot
go run ./cmd/plan --conversation 1 --key review --text "Organize materials for review" --expires "$( (Get-Date).AddDays(7).ToString('o') )"
```

Reuse the same conversation and `--key` to update a plan. Keep the text and expiry arguments and add `--status completed` or `--status cancelled` to close it.

## Context settings

| Environment variable | Default |
| --- | ---: |
| `QWEN_CONTEXT_WINDOW` | 32768 |
| `QWEN_MAX_OUTPUT_TOKENS` | 2048 |
| `CONTEXT_RUNTIME_CONTEXT_ENABLED` | false |
| `CONTEXT_TIMEZONE` | UTC |
| `CONTEXT_SUMMARY_OUTPUT_TOKENS` | 1024 |

[Context budget](docs/en/context/context-budget.md) allocates up to 30% of the model window to raw history and 20% plus unused raw space to summaries. Chat always uses memory and logs budget usage, provisional summary statistics and timing to stderr.

## Tests

Run `go test ./...`. Set `GONVERSATIN_TEST_DATABASE_URL` to include PostgreSQL integration tests. They apply migrations in an isolated schema and clean up test data.
