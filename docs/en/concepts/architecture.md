# Architecture

[Docs](../README.md) · [简体中文](../../zh-CN/concepts/architecture.md)

```mermaid
flowchart LR
    chat --> Runtime
    web --> Runtime
    web --> dreaming
    Runtime --> Qwen
    Runtime --> Registry
    Runtime --> WC[Working Context]
    WC <--> DB[(PostgreSQL)]
    dreaming <--> DB
    dreaming --> Qwen
```

## Inside a run

`cmd/chat` loads settings, resolves the conversation ID and wires the model, tools and context manager into `Runtime`. Three interfaces define the main responsibilities.

| Interface | Implementation | Responsibility |
| --- | --- | --- |
| `Model` | `internal/qwen` | Converts model responses into final answers or tool calls |
| `Tools` | `internal/tools` | Supplies definitions and dispatches calls by name |
| `workingcontext.Store` | `internal/postgres` | Acquires the conversation lock and provides a `Journal` for the run |

`WorkingContext` saves messages through the journal and selects history for each inference step. `internal/conversation` defines the messages, requests and receipts shared across packages.

## Between runs

Dreaming summarizes messages and updates the shared snapshot from new memories. Web starts both jobs and shares its Qwen client and PostgreSQL store with them. The standalone `cmd/dreaming` command can run continuously or process one batch. PostgreSQL locks and cursors coordinate the jobs across processes.

Source · [cmd/chat/main.go](../../../cmd/chat/main.go) · [internal/workingcontext/context.go](../../../internal/workingcontext/context.go)
