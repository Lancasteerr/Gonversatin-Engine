# 上下文预算

[文档目录](../README.md) · [English](../../en/context/context-budget.md)

默认窗口为 32,768，预留 2,048 给模型输出，输入最多使用 **30,720**。引擎按 UTF-8 字节数和消息封装开销估算 Token，实际用量由模型分词方式决定。

## 空间分配顺序

1. 先计入系统提示词、工具定义、当前 Run 和可选时间尾注。必需输入超限时返回 `ErrBudgetExceeded`。
2. 整组尝试加入恢复记录，再从最近一轮向前保留完整历史，默认最多两轮。某轮放不下时停止向前选取。
3. 尝试加入偏好和计划，两个区块的上限分别为 2,400 和 1,200。
4. 若[概要有缺口](memory.md)，再次组装时可向前多检查两轮，补入缺少概要的原文。
5. 用剩余空间放入短期概要，最多 2,400。优先选最新的概要，发送时按时间正序排列。

各区块的上限共享同一份输入预算。最终排列见[工作上下文](working-context.md)。

## CLI 单轮限制

| 项目 | 默认上限 |
| --- | ---: |
| 用户输入 | 4,096 字节 |
| 单个工具的参数、结果 | 各 1,024 字节 |
| 每批工具调用 | 4 个 |
| 本轮消息累计开销 | 8,000 估算 Token |

工具结果过大时使用短回执，给同批剩余调用留出回执空间。

源码 · [internal/workingcontext/assemble.go](../../../internal/workingcontext/assemble.go) · [internal/runtime/limits.go](../../../internal/runtime/limits.go) · [internal/conversation/budget.go](../../../internal/conversation/budget.go)
