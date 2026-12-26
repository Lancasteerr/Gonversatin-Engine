# 持久化

[文档目录](../README.md) · [English](../../en/storage/persistence.md)

`conversations` 保存会话 ID 和创建时间。`messages` 按会话追加消息，以 `(conversation_id, seq)` 为主键。一次 Run 的消息共用 `run_id`，无需单独的运行表。

## Violet 的会话归属

[迁移 0008](../../../migrations/0008_dolls.sql) 为单用户库添加 `dolls`。常量唯一索引限制表中最多一行，Web 启动时通过事务补齐首次绑定。普通会话的 `conversations.doll_id` 为空。Violet 的每段会话都保留归属，`dolls.conversation_id` 只指向当前会话。延迟检查的组合外键在提交时确保这条会话属于同一个 Doll。

[重置](../../../internal/postgres/dolls.go)先锁定绑定行并核对客户端的会话 ID，再尝试获取与聊天相同的会话执行锁。在同一事务中创建空白会话并更新指向。聊天取得执行锁后再次检查归属，历史读取使用同一只读快照检查归属和加载消息。

旧会话仅供数据库审计，后续短期整理跳过这些会话。普通聊天、Violet 和重置前提取的记忆仍按现有全局游标整理到同一共享快照。详见 [Violet 接口](../web/api.md#violet)。

## 乘法示例的四条记录

| seq | kind | run_id | assistant_seq | call_id |
| ---: | --- | --- | ---: | --- |
| 1 | user | R1 | | |
| 2 | assistant_tool_calls | R1 | | |
| 3 | tool_receipt | R1 | 2 | C1 |
| 4 | assistant_final | R1 | | |

第 2 条消息的 JSON 内容包含调用 `C1`。第 3 条回执引用第 2 条消息，数据库从回执中提取 `assistant_seq` 和 `call_id`。同一会话中这对值唯一，防止重复写入回执。第 4 条最终回复标记完整交互的结束。

## 其他表

| 表 | 保存内容 |
| --- | --- |
| `short_term_entries` | 每轮概要、来源及对应的用户和最终回复序号 |
| `short_term_progress` | 短期作业的处理进度和版本 |
| `memories` | 记忆正文、来源会话、用户消息序号和时间 |
| `user_snapshot` | 单账号共享的节点树及全局记忆游标 |

用户输入与工具事件逐条提交，最终回复和本轮记忆一起提交。分配全局记忆序号前在短事务中串行化写入，防止先提交的较大序号越过尚未提交的小序号。

源码 · [migrations/0001_init.sql](../../../migrations/0001_init.sql) · [migrations/0002_short_term.sql](../../../migrations/0002_short_term.sql) · [migrations/0003_preferences_and_plans.sql](../../../migrations/0003_preferences_and_plans.sql) · [migrations/0004_history_pages.sql](../../../migrations/0004_history_pages.sql) · [migrations/0005_shared_memory.sql](../../../migrations/0005_shared_memory.sql) · [migrations/0006_retire_preferences.sql](../../../migrations/0006_retire_preferences.sql) · [migrations/0007_retire_plans.sql](../../../migrations/0007_retire_plans.sql)
