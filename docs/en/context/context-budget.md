# Context budget

[Docs](../README.md) · [简体中文](../../zh-CN/context/context-budget.md)

The default window holds 32,768 tokens. Reserving 2,048 for output leaves **30,720** for input. The engine estimates cost from UTF-8 byte lengths and message overhead. Actual usage depends on the model’s tokenizer.

## Allocation order

1. Count the system prompt, tool definitions, current run and optional time suffix. If these exceed the input limit, return `ErrBudgetExceeded`.
2. Try recovery records as a group, then add whole snapshot nodes up to one third of the input budget. Active plans retain their 1,200 cap.
3. Cap history at the smaller of **50%** of the model window and remaining input space. Use up to **30%** of the window for complete runs, newest first. Stop at the first run that does not fit.
4. Summaries receive **20%** plus unused raw space, subject to the history cap. Raw messages cannot borrow summary space. Select whole entries and skip [unfilled gaps](memory.md). Count the title, dates and line breaks.
5. With the default window, 8,000 tokens of raw history leave up to 8,384 for summaries. If only 9,000 tokens remain for history, summaries get at most 1,000. During tool calls, evict oldest summaries first, then the oldest raw runs, using their stored summaries if space allows.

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
