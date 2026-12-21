# 项目概述与现有能力

[文档目录](../README.md) · [English](../../en/concepts/overview.md)

Gonversatin Engine 是用 Go 编写的对话引擎。每次执行 `chat` 接收一条输入，指定相同的会话 ID 即可接着聊。

以“调用 multiply 计算 17 × 23”为例，模型发出调用请求，Runtime 在本地执行乘法，把结果交回模型生成回复。下一轮问“刚才的乘积是多少？”时，Working Context 从 PostgreSQL 取回近期记录，组装新的模型请求。

| 入口 | 能力 | 边界 |
| --- | --- | --- |
| [chat](../runtime/agent-loop.md) | 调用 Qwen、执行工具、保存消息 | 同一会话一次运行一轮，内置工具只有 `multiply` |
| [dreaming](../dreaming/dreaming.md) | 整理会话概要，维护跨会话用户快照 | 随 Web 常驻，也支持独立常驻或单次执行 |

[系统架构](architecture.md)介绍两个入口如何共享数据。
