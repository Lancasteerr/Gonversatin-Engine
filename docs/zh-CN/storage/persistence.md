# 持久化

[文档目录](../README.md) · [English](../../en/storage/persistence.md)

`conversations` 保存会话 ID 和创建时间。`messages` 按会话追加消息，以 `(conversation_id, seq)` 为主键。一次 Run 的消息共用 `run_id`，无需单独的运行表。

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
| `preference_snapshots` | 会话偏好及处理进度 |
| `conversation_plans` | 以会话和计划键定位的描述、状态与到期时间 |

概要更新保留原始消息。聊天期间的写入与[中断恢复](../runtime/recovery.md)按消息处理，后台作业按批发布记忆。

源码 · [migrations/0001_init.sql](../../../migrations/0001_init.sql) · [migrations/0002_short_term.sql](../../../migrations/0002_short_term.sql) · [migrations/0003_preferences_and_plans.sql](../../../migrations/0003_preferences_and_plans.sql) · [migrations/0004_history_pages.sql](../../../migrations/0004_history_pages.sql)
