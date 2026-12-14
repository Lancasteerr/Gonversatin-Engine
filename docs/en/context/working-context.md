# Working context

[Docs](../README.md) · [简体中文](../../zh-CN/context/working-context.md)

A `WorkingContext` lives for one run. It opens with recent completed turns, candidate raw messages and any tool records needed for recovery from the previous run.

- `Append` commits a message, adds the sequenced message to the current run and updates its estimated cost.
- `Prepare` reloads summaries, preferences and active plans before each main model call and combines them with committed messages from this run.

## Input order

The default path sends selected content in this order, skipping empty sections.

1. System prompt.
2. Preferences, active plans and recent summaries as separate user messages.
3. Selected complete runs, oldest first.
4. Tool calls and receipts from an interrupted previous run.
5. The current prompt, calls and receipts.
6. Optional reference time, appended only when sending the request.

Tool definitions and the output limit travel separately in the request. [Budget rules](context-budget.md) determine which sections fit.

## One representation per run

Suppose three runs have finished and the second calculated `17 × 23`. A fourth prompt asks for the product. Given enough space, the request includes a summary of run one and the original messages from runs two and three. Even if summaries exist for all three, the assembler skips the last two summaries by `run_id`.

Set `CONTEXT_MEMORY_ENABLED=false` to use the legacy path with a cumulative summary and raw messages after the compaction cursor.

Source · [internal/workingcontext/context.go](../../../internal/workingcontext/context.go) · [internal/workingcontext/recent.go](../../../internal/workingcontext/recent.go) · [internal/workingcontext/assemble.go](../../../internal/workingcontext/assemble.go)
