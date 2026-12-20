# 工作上下文

[文档目录](../README.md) · [English](../../en/context/working-context.md)

每个 Run 创建独立的工作上下文，启动时读取上一轮中断的工具批次。

- `Append` 先提交消息，再把带序号的消息加入当前 Run，累计估算开销。
- 首次调用 `Prepare` 时按预算选择历史。后续推理复用已选历史，每次刷新用户快照、有效计划及当前轮输入，空间不足时收缩历史。

## 模型看到的顺序

默认路径按以下顺序发送入选内容。空区块直接省略。

1. 系统提示词。
2. 共享用户快照、有效计划、近期概要，分别以用户消息形式提供。
3. 入选的完整历史 Run，按时间从早到晚排列。
4. 上一轮中断时的工具调用和回执。
5. 当前 Run 的用户输入、工具调用和回执。
6. 可选的运行时参考时间，仅在发送请求时追加。

工具定义和最大输出量随请求单独传递。各区块按[预算规则](context-budget.md)筛选。

## 同一轮历史只出现一次

例如原文区恰好容纳第 2、3 轮，即使三轮均有概要，概要区也只考虑第 1 轮。下一轮会重新计算边界。

源码 · [internal/workingcontext/context.go](../../../internal/workingcontext/context.go) · [internal/workingcontext/recent.go](../../../internal/workingcontext/recent.go) · [internal/workingcontext/assemble.go](../../../internal/workingcontext/assemble.go)
