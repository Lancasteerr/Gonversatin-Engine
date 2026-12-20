# Dreaming 后台作业

[文档目录](../README.md) · [English](../../en/dreaming/dreaming.md)

短期概要按会话处理完整交互。共享快照只消费聊天时采集的新记忆。两个作业均由外部调度，每次处理一批。

```powershell
go run ./cmd/dreaming --job short-term
go run ./cmd/dreaming --job snapshot
```

## 短期概要

`short-term` 优先处理游标后的新交互，随后分批回补早期缺口，调用模型逐轮生成概要。每个会话的每个 Run 只有一条概要。聊天时生成的临时概要只能补缺，后台发布时可以覆盖临时版本，并同步推进处理进度。

## 共享用户快照

例如，用户在会话 A 决定“项目首版规模可控，先不引入向量库”。聊天把独立可懂的描述写入 `memories`。运行 `snapshot` 后，全新的会话 B 能从快照了解选择、原因和适用范围。切换会话不会共享原文、概要或计划。

1. 按全局游标取连续的新记忆，默认最多 8 条，可用 `--batch` 调整。`snapshot` 不接受指定会话。没有新记忆就退出，不调用模型。
2. 模型读取日期、旧快照和新增记忆。每一步都能看到最新工作副本，只能用 `create_node`、`update_node`、`remove_node` 编辑。省略字段保留原值，显式 `null` 清除可选值。移动通过 `parent_id` 完成，删除限于叶节点。
3. 传入 `memory_ids` 关联本批记忆，传入 `source_node_ids` 继承已有节点的活跃时间。重复信息只需确认。重命名、移动和整理不会自行刷新时间。静默按实际经过的小时数计算，子树活动单独展示。模型据此压缩过程、保留有用的结果。长期静默不能证明事项已完成。
4. 模型以“完成”结束后，原子发布快照和本批游标。无变化也可推进游标。旧游标不能覆盖新版本。失败时整批重试，已消费的记忆保留在数据库，后续整理不回读。

## 运行限制

快照作业每批最多 12 次推理、90 秒。存储 JSON 的字节上限为输入预算的三分之一。首轮为后续变更和工具回执预留五分之一。首条记忆无法放入时会报错，需增大窗口或调整输出预留。工具参数非法、超限或中断均不发布。短期作业可用 `--conversation` 或 `--limit` 限制处理范围。

源码 · [cmd/dreaming/main.go](../../../cmd/dreaming/main.go) · [internal/dreaming/short_term.go](../../../internal/dreaming/short_term.go) · [internal/dreaming/run.go](../../../internal/dreaming/run.go)
