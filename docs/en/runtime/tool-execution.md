# Tool execution

[Docs](../README.md) · [简体中文](../../zh-CN/runtime/tool-execution.md)

Each `Registry` entry pairs a tool definition with its handler. `Definitions()` supplies the name, description and parameter schema to the model. `Execute()` looks up the handler by name. The built-in `multiply` takes two 32-bit integers, `a` and `b`, and computes their product in 64 bits.

## Processing a batch

1. Check batch size, argument size and remaining run budget. Each call needs a nonempty ID unique within the batch.
2. Mark the calls `pending` and commit the batch as one message. A write error stops dispatch so every dispatched call has a durable record.
3. If another inference step is available, run the tools in order. Save each receipt before dispatching the next call.

## Receipts

| Status | Example |
| --- | --- |
| `succeeded` | `multiply` returns `{"product":391}` |
| `failed` | Unknown tool or missing argument `b` |
| `unconfirmed` | The 15-second wait expires or cancellation occurs before a result arrives |

An oversized result is replaced with a short notice. `ResultTooLarge` flags the substitution while the receipt retains the execution status. A tool may keep running after the wait expires. See [Recovery](recovery.md).

Source · [internal/tools/registry.go](../../../internal/tools/registry.go) · [internal/runtime/tools.go](../../../internal/runtime/tools.go)
