# Gonversatin Engine

[简体中文](README.zh-CN.md) · [Documentation](docs/en/README.md) · [Agent loop](docs/en/runtime/agent-loop.md) · [Working context](docs/en/context/working-context.md)

A Go conversation engine. Each CLI invocation accepts one prompt and calls Qwen for tool requests or a final answer. PostgreSQL stores the conversation and tool records for future model requests.

## Quick start

Use Go 1.25+, PostgreSQL and a Qwen model that supports tool calling and strict JSON Schema together. From the project root, run `Copy-Item .env.example .env` and fill in `DATABASE_URL`, `QWEN_BASE_URL` and `DASHSCOPE_API_KEY`. The base URL ends in `/compatible-mode/v1`. `QWEN_MODEL` defaults to `qwen4-max`.

[Check the configured endpoint](docs/en/runtime/agent-loop.md#model-compatibility-check) before deployment. Thinking defaults to low effort. With thinking disabled, `qwen4-max` may skip tools or append a Markdown fence to JSON, causing chat or snapshot publication to fail.

Process environment variables take precedence over the current directory’s `.env`, followed by built-in defaults. Set `$env:DATABASE_URL` separately for `psql` to point to the same database. Apply pending migrations in order.

Stop older chat and background processes and disable calls to the old `plan` command before upgrading. Migration 0006 permanently drops the old preference table. **Migration 0007 permanently drops the conversation plan table and all its records** without exporting them or importing them into the shared snapshot. Messages, summaries, memories and published snapshots stay intact.

```powershell
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0001_init.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0002_short_term.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0003_preferences_and_plans.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0004_history_pages.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0005_shared_memory.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0006_retire_preferences.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0007_retire_plans.sql
psql "$env:DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/0008_dolls.sql
go run ./cmd/chat --prompt "Use multiply to calculate 17 times 23"
go run ./cmd/chat --conversation 1 --prompt "What was the product?"
```

Replace `1` in the second chat command with the conversation ID printed to stderr by the first run. The final answer goes to stdout.

Migration 0008 keeps existing chats intact. On first startup, `go run ./cmd/web` creates one [Violet identity](docs/zh-CN/web/api.md#violet) and its current conversation. A reset keeps that identity, starts a fresh conversation and retains the previous transcript for database audits only. Long-term memory remains shared.

## Memory

All conversations share one [user snapshot](docs/en/context/memory.md). The initial snapshot starts empty, with no backfill from old conversations. Chat captures memories with the final reply. Other conversations see the changes after the next successful `snapshot` job. Replace any scheduled `preferences` command with `snapshot`.

`go run ./cmd/web` starts [Dreaming](docs/en/dreaming/dreaming.md) automatically. It checks both jobs immediately. After each batch, the summary job waits 30 seconds and the snapshot job waits two minutes by default. Idle checks make no model calls.

The chat CLI does not start background jobs. To run both continuously without Web, use `go run ./cmd/dreaming --once=false --job all` in another terminal. The following commands still process one batch and exit.

```powershell
go run ./cmd/dreaming --job short-term
go run ./cmd/dreaming --job snapshot
```

## Model and context settings

| Environment variable | Default |
| --- | ---: |
| `QWEN_ENABLE_THINKING` | `true` |
| `QWEN_REASONING_EFFORT` | `low` |
| `QWEN_CONTEXT_WINDOW` | 32768 |
| `QWEN_MAX_OUTPUT_TOKENS` | 2048 |
| `CONTEXT_RUNTIME_CONTEXT_ENABLED` | false |
| `CONTEXT_TIMEZONE` | UTC |
| `CONTEXT_SUMMARY_OUTPUT_TOKENS` | 1024 |

Chat, summaries and snapshot jobs share these thinking settings. `QWEN_REASONING_EFFORT` accepts `minimal`, `low`, `medium`, `high`, `xhigh` and `max`. The effective levels depend on the model. Setting `QWEN_ENABLE_THINKING=false` disables thinking and omits `reasoning_effort` from requests. Restart long-running processes after changing these settings.

[Context budget](docs/en/context/context-budget.md) allocates up to 30% of the model window to raw history and 20% plus unused raw space to summaries. Chat always uses memory and logs budget usage, provisional summary statistics and timing to stderr.

## Tests

Run `go test ./...`. Set `GONVERSATIN_TEST_DATABASE_URL` to include PostgreSQL integration tests. They apply migrations in an isolated schema and clean up test data.
