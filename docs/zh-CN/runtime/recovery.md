# 中断与恢复

[文档目录](../README.md) · [English](../../en/runtime/recovery.md)

同一会话一次只允许一个 Run。PostgreSQL 连接持有会话锁，每条消息独立提交。进程退出后，连接关闭，锁随之释放，已提交的消息保留。

## 上一轮缺少回执

默认路径在打开下一轮时检查上一轮的末条消息。若缺少最终回复，系统单独读取其中最近的工具批次，按批次消息序号和调用 ID 配对回执。

例如，同一批有 A、B 两次调用，只有 A 的回执写入成功。

| 数据库中的记录 | 回放给模型的顺序 |
| --- | --- |
| 调用批次 A、B | 调用批次 A、B |
| A 的真实回执 | A 的真实回执 |
| 无 | B 的临时回执，状态为 `unconfirmed` |

临时回执只用于组装模型输入，不写回数据库。预算不足时整组恢复记录会被省略。

没有回执的调用可能尚未开始，也可能已经执行。引擎不会自动重试，也不保证外部操作恰好执行一次。新输入开启新的 Run。

源码 · [internal/postgres/recovery.go](../../../internal/postgres/recovery.go) · [internal/workingcontext/replay.go](../../../internal/workingcontext/replay.go)
