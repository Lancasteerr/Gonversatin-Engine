# 系统架构

[文档目录](../README.md) · [English](../../en/concepts/architecture.md)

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

## 一轮对话

`cmd/chat` 读取配置、解析会话 ID，并把模型、工具和上下文管理器交给 `Runtime`。三个接口划分了运行循环的职责。

| 接口 | 实现 | 职责 |
| --- | --- | --- |
| `Model` | `internal/qwen` | 将模型响应转换为最终回复或工具调用 |
| `Tools` | `internal/tools` | 提供工具定义，按名称分发调用 |
| `workingcontext.Store` | `internal/postgres` | 获取会话锁，提供本轮读写记录的 `Journal` |

`WorkingContext` 通过 `Journal` 保存消息，并为每次推理选择历史记录。模块间传递的消息、请求和回执定义在 `internal/conversation`。

## 跨轮次的数据

Dreaming 从原始消息生成概要，从新增记忆更新共享用户快照。`cmd/web` 启动两个作业，与前台共享 Qwen 客户端和 PostgreSQL Store。`cmd/dreaming` 可以独立常驻或只运行一批，通过同一数据库的作业锁和游标协调进度。

源码 · [cmd/chat/main.go](../../../cmd/chat/main.go) · [internal/workingcontext/context.go](../../../internal/workingcontext/context.go)
