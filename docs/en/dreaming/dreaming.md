# Dreaming jobs

[Docs](../README.md) · [简体中文](../../zh-CN/dreaming/dreaming.md)

Dreaming derives memory from completed exchanges. Each job reads the original turns and tracks the final message sequence it has processed. The jobs can run on independent schedules.

```powershell
go run ./cmd/dreaming --job short-term
go run ./cmd/dreaming --job preferences
```

## Short-term summaries

`short-term` processes new turns first, then backfills earlier gaps in batches, and asks the model for one summary per turn. Each run has one summary slot per conversation. Chat can fill an empty slot provisionally. The job can replace that entry and advance its progress in the same publication.

## Preferences

`preferences` sends the previous preferences and new turns to the model. Each preference points to a user message through `source_seq`. For example, “Please reply in Chinese from now on” can become a preference traceable to that prompt. After validation, the job saves the snapshot and progress together.

## Scheduling

Each invocation processes one batch and exits. If one conversation fails, the command continues with the others and reports errors at the end. Unpublished results leave progress unchanged so a later invocation can retry.

Source · [cmd/dreaming/main.go](../../../cmd/dreaming/main.go) · [internal/dreaming/short_term.go](../../../internal/dreaming/short_term.go) · [internal/dreaming/preferences.go](../../../internal/dreaming/preferences.go)
