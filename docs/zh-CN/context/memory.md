# 记忆与计划

[文档目录](../README.md) · [English](../../en/context/memory.md)

记忆按会话隔离。两个会话即使来自同一用户，也各自维护偏好。

| 信息 | 来源 | 用途 |
| --- | --- | --- |
| 近期原文 | 已完成 Run 的消息，含工具记录 | 保留调用参数、结果和回复细节 |
| 短期概要 | 每个 Turn 的用户输入和最终回复 | 用较少空间保留较早的交互 |
| 长期偏好 | Dreaming 从原始交互提取，保留用户消息序号 | 在后续请求中提供表达习惯等参考 |
| 有效计划 | 外部通过 `plan` 写入 | 提供仍在进行的事项和到期时间 |

## 短期窗口

`CONTEXT_SHORT_TERM_MESSAGES` 默认值为 48。每个 Turn 占一问一答两个名额，窗口覆盖最近 24 个完整交互。工具消息不占名额。最终能放入多少原文和概要取决于[预算](context-budget.md)。

若某轮既未选入原文也没有概要，`chat` 每个 Run 最多尝试一次临时摘要，优先处理最近两个缺口，生成限时 5 秒。失败时沿用已读取的内容。成功写入的临时概要可跨轮复用，直到 [Dreaming](../dreaming/dreaming.md) 发布正式概要。

## 计划的有效期

同一会话内再次写入相同的 `--key` 会更新计划。每次组装只读取状态为 `active` 且尚未过期的计划。将状态改为 `completed` 或 `cancelled` 即可提前移出计划区块。

源码 · [internal/shortterm/fallback.go](../../../internal/shortterm/fallback.go) · [cmd/plan/main.go](../../../cmd/plan/main.go)
