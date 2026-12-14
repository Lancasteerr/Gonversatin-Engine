# Overview and capabilities

[Docs](../README.md) · [简体中文](../../zh-CN/concepts/overview.md)

Gonversatin Engine is a Go conversation engine. Each invocation of `chat` accepts one prompt. Reuse the conversation ID to continue the exchange.

For “Use multiply to calculate 17 × 23,” the model requests a tool call. The runtime computes the product locally and sends it back to the model for a final answer. When the next prompt asks “What was the product?”, the working context builds a fresh request from recent records in PostgreSQL.

| Command | Capabilities | Scope |
| --- | --- | --- |
| [chat](../runtime/agent-loop.md) | Calls Qwen, runs tools and saves messages | One active run per conversation. The only built-in tool is `multiply`. |
| [dreaming](../dreaming/dreaming.md) | Summarizes recent exchanges and extracts preferences within a conversation | Processes one batch per invocation. Recurring runs need an external scheduler. |
| [plan](../context/memory.md) | Creates, updates or closes plans with expiry times | Plans provide context to the model. Scheduling and execution are external. |

[Architecture](architecture.md) shows how the three commands share data.
