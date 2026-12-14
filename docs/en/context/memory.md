# Memory and plans

[Docs](../README.md) · [简体中文](../../zh-CN/context/memory.md)

Memory belongs to a conversation. Two conversations maintain separate preferences even when they belong to the same user.

| Information | Source | Purpose |
| --- | --- | --- |
| Recent messages | Completed runs, including tool records | Preserve arguments, results and answer details |
| Short-term summaries | Each turn’s prompt and final answer | Cover older exchanges in less space |
| Long-term preferences | Original exchanges processed by Dreaming, with user message sequence numbers | Guide later responses, such as preferred writing style |
| Active plans | External input through `plan` | Supply ongoing tasks and expiry times |

## Short-term window

`CONTEXT_SHORT_TERM_MESSAGES` defaults to 48. Each turn counts as two messages, so the window covers the last 24 completed exchanges. Tool messages do not count toward that limit. The [budget](context-budget.md) controls how much fits in a request.

A gap occurs when a turn has neither selected raw messages nor a summary. Once per run at most, `chat` tries to summarize the two newest gaps with a five-second generation timeout. On failure it continues with the data already loaded. Saved provisional summaries remain reusable across runs until [Dreaming](../dreaming/dreaming.md) publishes replacements.

## Plan lifetime

Reusing a `--key` in the same conversation updates the plan. Each request includes only eligible plans with `active` status and a future expiry. Set the status to `completed` or `cancelled` to remove a plan from the section early.

Source · [internal/shortterm/fallback.go](../../../internal/shortterm/fallback.go) · [cmd/plan/main.go](../../../cmd/plan/main.go)
