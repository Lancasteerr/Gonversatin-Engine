# Persistence

[Docs](../README.md) · [简体中文](../../zh-CN/storage/persistence.md)

`conversations` stores the conversation ID and creation time. `messages` is an append-only log keyed by `(conversation_id, seq)`. Messages from one run share a `run_id`, so the schema needs no separate runs table.

## Four records for the multiplication example

| seq | kind | run_id | assistant_seq | call_id |
| ---: | --- | --- | ---: | --- |
| 1 | user | R1 | | |
| 2 | assistant_tool_calls | R1 | | |
| 3 | tool_receipt | R1 | 2 | C1 |
| 4 | assistant_final | R1 | | |

Message 2 contains call `C1` in its JSON payload. Receipt 3 references message 2. PostgreSQL extracts `assistant_seq` and `call_id` from the receipt and enforces uniqueness of the pair within the conversation. The final answer at sequence 4 closes the turn.

## Other tables

| Table | Contents |
| --- | --- |
| `short_term_entries` | Per-run summary, source and sequence numbers of the prompt and final answer |
| `short_term_progress` | Progress and version for the short-term job |
| `preference_snapshots` | Conversation preferences and processing progress |
| `conversation_plans` | Description, status and expiry keyed by conversation and plan key |
| `context_states` | Cumulative summary, cursor and version for legacy compaction |

Summary updates preserve the original messages. Chat writes and [recovery](../runtime/recovery.md) operate on individual messages. Background jobs publish memory in batches.

Source · [migrations/0001_init.sql](../../../migrations/0001_init.sql) · [migrations/0002_short_term.sql](../../../migrations/0002_short_term.sql) · [migrations/0003_preferences_and_plans.sql](../../../migrations/0003_preferences_and_plans.sql)
