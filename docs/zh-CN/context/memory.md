# 记忆

[文档目录](../README.md) · [English](../../en/context/memory.md)

同一账号的所有会话使用同一份已发布快照。原文和短期概要按会话隔离。快照始终带有配置时区的日期参照，即使关闭运行时时间尾注。模型结合日期和正文判断临时要求是否过期。

| 信息 | 来源 | 用途 |
| --- | --- | --- |
| 近期原文 | 已完成 Run 的消息，含工具记录 | 保留调用参数、结果和回复细节 |
| 短期概要 | 每个 Turn 的用户输入和最终回复 | 用较少空间保留较早的交互 |
| 共享快照 | 由 DreamRun 根据新增记忆和旧快照局部更新 | 提供事实、偏好、经历、事项进展及关键原因 |

## 短期窗口

原文和概要分别分页读取，轮数取决于[预算](context-budget.md)。概要从原文边界向前选取。临时压缩后仍缺失的轮次直接跳过，继续使用更早的概要。

若某轮既未选入原文也没有概要，`chat` 每个 Run 最多尝试一次临时摘要，优先处理最近两个缺口，生成限时 5 秒。失败时沿用已读取的内容。成功写入的临时概要可跨轮复用，直到 [Dreaming](../dreaming/dreaming.md) 发布正式概要。

源码 · [internal/shortterm/fallback.go](../../../internal/shortterm/fallback.go) · [internal/workingcontext/snapshot.go](../../../internal/workingcontext/snapshot.go)
