# 工具执行

[文档目录](../README.md) · [English](../../en/runtime/tool-execution.md)

`Registry` 把工具定义和执行函数放在同一个注册项里。`Definitions()` 向模型提供名称、描述和参数格式，`Execute()` 按名称查找函数。内置的 `multiply` 接收两个 32 位整数 `a` 和 `b`，用 64 位整数计算乘积。

## 一批调用的处理顺序

1. 校验批次数量、参数大小和本轮剩余预算。调用 ID 必须非空，且在批内唯一。
2. 将整批调用标为 `pending`，作为一条消息提交。提交失败时停止派发，避免执行没有可靠记录的调用。
3. 在还有下一步推理机会时，按顺序执行。每个调用单独写入回执，随后才处理下一个调用。

## 回执

| 状态 | 示例 |
| --- | --- |
| `succeeded` | `multiply` 返回 `{"product":391}` |
| `failed` | 工具未注册，或参数缺少 `b` |
| `unconfirmed` | 等待超过 15 秒或执行结果尚未返回时发生取消 |

超大结果会被简短说明替换，`ResultTooLarge` 标记内容超限，执行状态仍按实际结果记录。等待超时后工具可能仍在运行，详见[中断与恢复](recovery.md)。

源码 · [internal/tools/registry.go](../../../internal/tools/registry.go) · [internal/runtime/tools.go](../../../internal/runtime/tools.go)
