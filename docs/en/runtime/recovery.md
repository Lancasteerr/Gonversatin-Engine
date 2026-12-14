# Recovery

[Docs](../README.md) · [简体中文](../../zh-CN/runtime/recovery.md)

Only one run can hold a conversation’s PostgreSQL session lock at a time. Messages commit individually. When the process exits, the connection closes and releases the lock. Committed messages remain available.

## Missing receipts

At the start of a new run, the default path checks the last message of the previous run. If it lacks a final answer, the engine loads recent tool batches from that run separately. It matches receipts by batch message sequence and call ID.

Suppose a batch contains calls A and B, but only A’s receipt was saved.

| Stored record | Replay order for the model |
| --- | --- |
| Batch with A and B | Batch with A and B |
| Recorded receipt for A | Recorded receipt for A |
| None | Temporary `unconfirmed` receipt for B |

The temporary receipt exists only in the model input. If the recovery messages exceed the remaining budget, the whole group is omitted.

A call with no receipt may have already executed or may never have started. The engine skips automatic retries and provides no exactly-once guarantee for external actions. The next prompt starts a new run.

Source · [internal/postgres/recovery.go](../../../internal/postgres/recovery.go) · [internal/workingcontext/replay.go](../../../internal/workingcontext/replay.go)
