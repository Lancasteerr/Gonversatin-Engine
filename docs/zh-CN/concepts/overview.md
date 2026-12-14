# 项目概述与现有能力

[文档目录](../README.md) · [English](../../en/concepts/overview.md)

Gonversatin Engine 是用 Go 编写的对话引擎。每次执行 `chat` 接收一条输入，指定相同的会话 ID 即可接着聊。

以“调用 multiply 计算 17 × 23”为例，模型发出调用请求，Runtime 在本地执行乘法，把结果交回模型生成回复。下一轮问“刚才的乘积是多少？”时，Working Context 从 PostgreSQL 取回近期记录，组装新的模型请求。

| 入口 | 能力 | 边界 |
| --- | --- | --- |
| [chat](../runtime/agent-loop.md) | 调用 Qwen、执行工具、保存消息 | 同一会话一次运行一轮，内置工具只有 `multiply` |
| [dreaming](../dreaming/dreaming.md) | 整理短期概要、提取会话内的用户偏好 | 每次处理一批，周期执行依赖外部调度 |
| [plan](../context/memory.md) | 写入、更新或结束有期限的计划 | 计划作为模型参考信息，执行时间和任务调度由外部管理 |

[系统架构](architecture.md)介绍三个入口如何共享数据。
