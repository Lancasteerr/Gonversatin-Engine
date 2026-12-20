# Architecture

[Docs](../README.md) · [简体中文](../../zh-CN/concepts/architecture.md)

```mermaid
flowchart LR
    chat --> Runtime
    Runtime --> Qwen
    Runtime --> Registry
    Runtime --> WC[Working Context]
    WC <--> DB[(PostgreSQL)]
    dreaming <--> DB
    dreaming --> Qwen
    plan --> DB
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

`cmd/dreaming` summarizes messages and updates the shared snapshot from new memories. `cmd/plan` maintains plans directly. Both commands run independently and share data with `chat` through PostgreSQL.

Source · [cmd/chat/main.go](../../../cmd/chat/main.go) · [internal/workingcontext/context.go](../../../internal/workingcontext/context.go)
