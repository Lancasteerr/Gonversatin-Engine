# Context budget

[Docs](../README.md) · [简体中文](../../zh-CN/context/context-budget.md)

The default window holds 32,768 tokens. Reserving 2,048 for output leaves **30,720** for input. The engine estimates cost from UTF-8 byte lengths and message overhead. Actual usage depends on the model’s tokenizer.

## Allocation order

1. Count the system prompt, tool definitions, current run and optional time suffix. If these exceed the input limit, return `ErrBudgetExceeded`.
2. Try the recovery records as a group. Then select complete runs, newest first, up to two by default. Stop at the first run that does not fit.
3. Try preferences and plans, capped at 2,400 and 1,200 respectively.
4. For [gaps in summary coverage](memory.md), a second pass can check two more older runs for raw messages without summaries.
5. Spend the remaining space on summaries, up to 2,400. Select the newest first and send them in chronological order.

All sections share the same input budget. See [Working context](working-context.md) for the final order.

## CLI limits per run

| Item | Default limit |
| --- | ---: |
| Prompt | 4,096 bytes |
| Arguments and result per tool call | 1,024 bytes each |
| Calls per batch | 4 |
| Cumulative message cost for this run | 8,000 estimated tokens |

A short receipt replaces an oversized result, preserving space for other receipts in the batch.

Source · [internal/workingcontext/assemble.go](../../../internal/workingcontext/assemble.go) · [internal/runtime/limits.go](../../../internal/runtime/limits.go) · [internal/conversation/budget.go](../../../internal/conversation/budget.go)
