# Working context

[Docs](../README.md) · [简体中文](../../zh-CN/context/working-context.md)

Each run loads any interrupted tool batch from the previous run into its own working context.

- `Append` commits a message, adds the sequenced message to the current run and updates its estimated cost.
- The first `Prepare` selects history. Later calls reuse it, refresh the user snapshot, plans and current input, and shrink history when necessary.

## Input order

The default path sends selected content in this order, skipping empty sections.

1. System prompt.
2. The shared user snapshot, active plans and recent summaries as separate user messages.
3. Selected complete runs, oldest first.
4. Tool calls and receipts from an interrupted previous run.
5. The current prompt, calls and receipts.
6. Optional reference time, appended only when sending the request.

Tool definitions and the output limit travel separately in the request. [Budget rules](context-budget.md) determine which sections fit.

## One representation per run

If only runs two and three fit as raw messages, only run one is eligible for a summary. The next run recalculates this boundary.

Source · [internal/workingcontext/context.go](../../../internal/workingcontext/context.go) · [internal/workingcontext/recent.go](../../../internal/workingcontext/recent.go) · [internal/workingcontext/assemble.go](../../../internal/workingcontext/assemble.go)
