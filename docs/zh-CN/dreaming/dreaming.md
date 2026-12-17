# Dreaming 后台作业

[文档目录](../README.md) · [English](../../en/dreaming/dreaming.md)

Dreaming 从已完成的对话中整理记忆。两个作业分别读取原始交互，各自记录处理到的最终回复序号，可以按不同频率调度。

```powershell
go run ./cmd/dreaming --job short-term
go run ./cmd/dreaming --job preferences
```

## 短期概要

`short-term` 优先处理游标后的新交互，随后分批回补早期缺口，调用模型逐轮生成概要。每个会话的每个 Run 只有一条概要。聊天时生成的临时概要只能补缺，后台发布时可以覆盖临时版本，并同步推进处理进度。

## 用户偏好

`preferences` 将上一版偏好和新交互交给模型。每条偏好用 `source_seq` 指向原始用户消息。例如，“以后请用中文回答”可以成为偏好，来源可追溯到这条输入。校验通过后，作业一起保存偏好快照和进度。

## 调度

每次命令处理一批后退出。某个会话处理失败时，命令继续处理其他会话，最后汇总错误。未发布的结果不会推进进度，下次运行可继续处理。

源码 · [cmd/dreaming/main.go](../../../cmd/dreaming/main.go) · [internal/dreaming/short_term.go](../../../internal/dreaming/short_term.go) · [internal/dreaming/preferences.go](../../../internal/dreaming/preferences.go)
