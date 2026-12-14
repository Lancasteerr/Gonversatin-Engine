# 工作上下文

[文档目录](../README.md) · [English](../../en/context/working-context.md)

一个 `WorkingContext` 服务于一个 Run。启动时加载近期完整交互、候选原文和上一轮的工具恢复记录。

- `Append` 先提交消息，再把带序号的消息加入当前 Run，累计估算开销。
- `Prepare` 在每次主模型调用前重读概要、偏好和有效计划，与本轮已提交的消息一起组装请求。

## 模型看到的顺序

默认路径按以下顺序发送入选内容。空区块直接省略。

1. 系统提示词。
2. 用户偏好、有效计划、近期概要，分别以用户消息形式提供。
3. 入选的完整历史 Run，按时间从早到晚排列。
4. 上一轮中断时的工具调用和回执。
5. 当前 Run 的用户输入、工具调用和回执。
6. 可选的运行时参考时间，仅在发送请求时追加。

工具定义和最大输出量随请求单独传递。各区块按[预算规则](context-budget.md)筛选。

## 同一轮历史只出现一次

假设前三轮都已完成，第二轮计算了 `17 × 23`。第四轮追问乘积时，若预算充足，请求会带上第一轮概要和第二、三轮原文。即使三轮都有概要，组装器也会按 `run_id` 跳过第二、三轮的概要。

设置 `CONTEXT_MEMORY_ENABLED=false` 可切换到旧路径，使用累计摘要和压缩游标之后的原文。

源码 · [internal/workingcontext/context.go](../../../internal/workingcontext/context.go) · [internal/workingcontext/recent.go](../../../internal/workingcontext/recent.go) · [internal/workingcontext/assemble.go](../../../internal/workingcontext/assemble.go)
