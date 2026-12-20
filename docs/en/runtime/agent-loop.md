# Agent loop

[Docs](../README.md) · [简体中文](../../zh-CN/runtime/agent-loop.md)

`chat` creates a conversation or opens an existing one with `--conversation`. The runtime validates the prompt, acquires the conversation lock and creates a `WorkingContext` for this run.

## A multiplication request

For “Use multiply to calculate 17 × 23,” the model can request a tool call and then answer in a second step.

```mermaid
sequenceDiagram
    participant R as Runtime
    participant W as WorkingContext
    participant M as Qwen
    participant T as Registry
    R->>W: Append(user)
    R->>W: Prepare()
    R->>M: Complete(request)
    M-->>R: multiply(a=17, b=23)
    R->>W: Append(assistant_tool_calls)
    R->>T: Execute(call)
    T-->>R: {"product":391}
    R->>W: Append(tool_receipt)
    R->>W: Prepare()
    R->>M: Complete(request)
    M-->>R: {"Reply":"17 × 23 = 391","Memories":[]}
    R->>W: Finish(Reply, Memories)
```

The first `Prepare` includes the prompt and available tools. The second also includes the model’s call and the tool result, `391`. The model can request more tools or answer directly. The runtime commits the final answer before returning its text to the CLI. The conversation lock is released as the run exits.

## Final output

The last inference produces `Reply` and a string array, `Memories`. Only the reply reaches chat history and stdout. An empty array is valid. If memories are missing or invalid, chat keeps the valid reply, discards the whole batch and reports the issue to stderr. A truncated response or unreadable reply stops the run without exposing internal data. Tools are never replayed automatically.

## Stopping conditions

The CLI allows two minutes and up to eight main model calls per run. If the last step returns a valid tool request, the runtime saves it and returns `ErrStepLimit` without dispatching it. A model or message write error also ends the run.

Related · [Tool execution](tool-execution.md) · [Working context](../context/working-context.md)

Source · [internal/runtime/run.go](../../../internal/runtime/run.go) · [cmd/chat/main.go](../../../cmd/chat/main.go)
