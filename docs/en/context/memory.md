# Memory

[Docs](../README.md) · [简体中文](../../zh-CN/context/memory.md)

All conversations share the latest published snapshot. Raw history and summaries remain conversation-specific. Even with the runtime time suffix disabled, the snapshot includes today’s date in the configured time zone. The model uses dates and context to interpret temporary requests.

| Information | Source | Purpose |
| --- | --- | --- |
| Recent messages | Completed runs, including tool records | Preserve arguments, results and answer details |
| Short-term summaries | Each turn’s prompt and final answer | Cover older exchanges in less space |
| Shared snapshot | DreamRun edits the previous snapshot using new memories | Supplies relevant preferences, background, decisions and project progress |

## Short-term window

Raw runs and summaries are paged separately according to the [budget](context-budget.md). Summary selection starts just before the oldest selected raw run. Gaps left after provisional summarization do not block earlier summaries.

A gap occurs when a turn has neither selected raw messages nor a summary. Once per run at most, `chat` tries to summarize the two newest gaps with a five-second generation timeout. On failure it continues with the data already loaded. Saved provisional summaries remain reusable across runs until [Dreaming](../dreaming/dreaming.md) publishes replacements.

Source · [internal/shortterm/fallback.go](../../../internal/shortterm/fallback.go) · [internal/workingcontext/snapshot.go](../../../internal/workingcontext/snapshot.go)
