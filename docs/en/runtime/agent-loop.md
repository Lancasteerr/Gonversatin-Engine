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

The first `Prepare` includes the prompt, available tools and output schema. Every request accounts for the schema before selecting history. The second also includes the model’s call and the tool result, `391`. The model can request more tools or answer directly. The runtime commits the final answer before returning its text to the CLI. The conversation lock is released as the run exits.

## Model compatibility check

All tasks set `response_format.type=json_schema` and `strict=true`. Chat and DreamRun also send tools and `tool_choice=auto`. The engine dispatches tools on `tool_calls` and checks final content on `stop`.

The opt-in check uses synthetic data, calls the configured model and incurs API charges. Set `GONVERSATIN_TEST_DATABASE_URL` to a dedicated test database and configure the model as for Chat. Run the check separately from the regular suite.

```powershell
$env:GONVERSATIN_TEST_QWEN = "1"
try { go test -count=1 -run '^TestQwenCompatibility$' -v ./internal/chat }
finally { Remove-Item Env:GONVERSATIN_TEST_QWEN }
```

For a manual check, use synthetic data in an isolated test database. Send a greeting, then request a multiplication and check the tool call, receipt and final reply. Verify summaries and snapshot completion after an edit. HTTP 200 alone does not show that the model enforced the schema. Hold deployment if the endpoint skips requested tools, adds code fences or rejects the combination. The engine never drops the schema or calls the model again to repair output.

## Final output

CLI and Web enable memory capture through `RunChat`. Other sources default to no capture. The `chat_final` schema requires `Reply` and a string array, `Memories`. Only the reply reaches chat history and stdout. An empty array is valid. If memories are missing or invalid, chat keeps the valid reply, discards the whole batch and reports the issue to CLI stderr or the Web service log. A duplicate `Reply`, unknown field, truncated response or unreadable reply stops the run without exposing internal data. Tools are never replayed automatically.

## Stopping conditions

The CLI allows two minutes and up to eight main model calls per run. If the last step returns a valid tool request, the runtime saves it and returns `ErrStepLimit` without dispatching it. A model or message write error also ends the run.

Related · [Tool execution](tool-execution.md) · [Working context](../context/working-context.md)

Source · [internal/runtime/run.go](../../../internal/runtime/run.go) · [cmd/chat/main.go](../../../cmd/chat/main.go)
