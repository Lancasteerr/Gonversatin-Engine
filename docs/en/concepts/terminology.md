# Terminology

[Docs](../README.md) · [简体中文](../../zh-CN/concepts/terminology.md)

| Term | Meaning |
| --- | --- |
| Conversation | A sequence of runs identified by `conversation_id` |
| Run | Execution triggered by one prompt. Its messages share a `run_id`, even if interrupted. |
| DreamRun | Updates the shared snapshot using new memories after a global cursor. Its tools run outside chat history. |
| Step | One call to the main model in the runtime loop |
| Message | A single record such as a prompt, tool call batch, receipt or final answer |
| Tool call | A call ID, tool name and arguments supplied by the model |
| Tool receipt | The status and content associated with one call |
| Turn | The prompt and final answer from a completed run, read by the short-term job |
| Working context | The history and current messages held for one run |
| Model request | Messages, tool definitions and output limit selected for one step |

The [multiplication example](../runtime/agent-loop.md) has one run, two steps and four messages. The short-term job reads one turn. An interruption before the final answer leaves the committed messages in place, but yields no turn.

Source · [internal/conversation/turn.go](../../../internal/conversation/turn.go) · [internal/conversation/message.go](../../../internal/conversation/message.go)
