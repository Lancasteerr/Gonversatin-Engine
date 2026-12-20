# 核心术语

[文档目录](../README.md) · [English](../../en/concepts/terminology.md)

| 术语 | 含义 |
| --- | --- |
| Conversation · 会话 | 以 `conversation_id` 标识，包含多轮运行 |
| Run · 运行轮次 | 一条用户输入触发的执行过程，以 `run_id` 串联消息，可能中断 |
| DreamRun · 快照整理 | 从游标后的新记忆更新共享用户快照，工具过程独立于聊天历史 |
| Step · 推理步骤 | 运行循环中的一次主模型调用 |
| Message · 消息 | 用户输入、工具调用批次、工具回执或最终回复等单条记录 |
| Tool Call · 工具调用 | 模型指定的调用 ID、工具名和参数 |
| Tool Receipt · 工具回执 | 与一次调用对应的状态和内容 |
| Turn · 完整交互 | 从已完成的 Run 中取出的用户输入与最终回复，供短期概要作业读取 |
| Working Context · 工作上下文 | 在一个 Run 内维护的历史和当前消息 |
| Model Request · 模型请求 | 为一个 Step 选出的消息、工具定义和输出限制 |

[乘法示例](../runtime/agent-loop.md)包含 1 个 Run、2 个 Step 和 4 条消息。短期概要作业从中读取 1 个 Turn。若在最终回复前中断，已写入的消息仍在，该 Run 不产生 Turn。

源码 · [internal/conversation/turn.go](../../../internal/conversation/turn.go) · [internal/conversation/message.go](../../../internal/conversation/message.go)
