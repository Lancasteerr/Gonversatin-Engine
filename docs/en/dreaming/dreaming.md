# Dreaming jobs

[Docs](../README.md) · [简体中文](../../zh-CN/dreaming/dreaming.md)

Run `go run ./cmd/web` to start both jobs as soon as the server binds its port. Short-term summaries use completed turns from each conversation. The shared snapshot consumes new memories captured during chat. Both jobs share the chat service’s Qwen client. A backlog may trigger model calls immediately. Idle checks only query PostgreSQL.

## Standalone commands

Choose one command. Press Ctrl+C to stop continuous operation. The defaults are one batch and the short-term job.

```powershell
# Run both jobs continuously or select one
go run ./cmd/dreaming --once=false --job all
go run ./cmd/dreaming --once=false --job short-term
go run ./cmd/dreaming --once=false --job snapshot

# Process one batch
go run ./cmd/dreaming --job short-term
go run ./cmd/dreaming --job snapshot
```

## Scheduling and shutdown

| Environment variable | Default | Default work per cycle |
| --- | --- | --- |
| `DREAMING_SHORT_TERM_INTERVAL` | `30s` | Up to 32 conversations and 8 turns per conversation |
| `DREAMING_SNAPSHOT_INTERVAL` | `2m` | Up to 8 new memories |

Each job checks immediately and waits independently after each cycle. Use positive durations with units. Failures double the delay up to five minutes. Longer configured intervals stay unchanged. Success resets the delay. A failed job leaves the other job and chat running. Single runs ignore interval settings.

Web and standalone commands coordinate with PostgreSQL advisory locks. Each active job holds a dedicated connection. Summaries lock one conversation and the snapshot uses a global lock. Chat uses separate locks. Continuous jobs skip busy work and single runs report it. Shutdown cancels active inference. Jobs resume from the published cursors on restart.

## Short-term summaries

`short-term` processes new turns first, then backfills earlier gaps in batches, and asks the model for one summary per turn. Each run has one summary slot per conversation. Chat can fill an empty slot provisionally. The job can replace that entry and advance its progress in the same publication.

Both summary paths use `short_term`, for example `{"Summaries":[{"run_id":"r1","summary":"Prefers Chinese"}]}`. Each item has exactly these fields. Summaries are limited to 60 Unicode code points and 240 bytes. Missing, duplicate or unknown run IDs invalidate the batch. Chat keeps its selected history and the background cursor stays in place.

## Shared snapshot

Suppose the user decides to skip a vector database because the first release has a small data set. Chat records the decision in `memories`. Once `snapshot` runs, a fresh conversation can see the decision, reason and scope. Raw history and summaries stay local to each conversation.

1. Read a contiguous batch after the global cursor. The default is eight memories. Use `--batch` to change it. The snapshot job rejects a conversation ID and skips inference when no new memories exist.
2. The model sees the date, the current tree and the new memories. It edits a working copy with `create_node`, `update_node` and `remove_node`. Omitted fields stay unchanged. Explicit `null` clears optional fields. Use `parent_id` to move nodes. Only leaves can be removed.
3. Use `memory_ids` to associate new evidence or `source_node_ids` to inherit activity from other nodes. A repeat can refresh activity without changing the text. Editing alone never resets the clock. The model sees hours of inactivity for a node and its subtree separately. It can condense details and preserve useful outcomes. Silence alone does not establish completion.
4. The `dream_final` response must be `{"Completed":true}`. After the capacity check, the job publishes the tree and cursor atomically. The old plain-text signal is invalid. A batch can advance the cursor without changing the tree. A stale cursor cannot overwrite a newer version. The next invocation retries a failed batch. Processed memories remain stored and are excluded from future batches.

## Limits

Each snapshot run has up to 12 model calls and 90 seconds. The serialized tree can occupy a third of the input budget in bytes. The first request reserves one fifth for changes and tool receipts. If the first memory does not fit, increase the window or adjust the output reservation. Invalid edits, budget failures and interruptions prevent publication. The short-term job accepts `--conversation` and `--limit`.

Source · [Web](../../../cmd/web/main.go) · [Standalone CLI](../../../cmd/dreaming/main.go) · [Scheduling](../../../internal/dreaming/service.go) · [Batch execution](../../../internal/dreaming/jobs.go)
