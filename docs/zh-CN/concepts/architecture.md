# 系统架构

[文档目录](../README.md) · [English](../../en/concepts/architecture.md)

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

## 一轮对话

`cmd/chat` 读取配置、解析会话 ID，并把模型、工具和上下文管理器交给 `Runtime`。三个接口划分了运行循环的职责。

| 接口 | 实现 | 职责 |
| --- | --- | --- |
| `Model` | `internal/qwen` | 将模型响应转换为最终回复或工具调用 |
| `Tools` | `internal/tools` | 提供工具定义，按名称分发调用 |
| `workingcontext.Store` | `internal/postgres` | 获取会话锁，提供本轮读写记录的 `Journal` |

`WorkingContext` 通过 `Journal` 保存消息，并为每次推理选择历史记录。模块间传递的消息、请求和回执定义在 `internal/conversation`。

## 跨轮次的数据

`cmd/dreaming` 从原始消息生成概要，从新增记忆更新共享用户快照。`cmd/plan` 直接维护计划。两个命令都通过 PostgreSQL 与 `chat` 共享数据，可以独立运行。

源码 · [cmd/chat/main.go](../../../cmd/chat/main.go) · [internal/workingcontext/context.go](../../../internal/workingcontext/context.go)
