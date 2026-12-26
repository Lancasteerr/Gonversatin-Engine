# Persistence

[Docs](../README.md) · [简体中文](../../zh-CN/storage/persistence.md)

`conversations` stores the conversation ID and creation time. `messages` is an append-only log keyed by `(conversation_id, seq)`. Messages from one run share a `run_id`, so the schema needs no separate runs table.

## Violet conversations

[Migration 0008](../../../migrations/0008_dolls.sql) adds `dolls`. A unique index on a constant permits at most one row in the single-user database. Web startup creates the initial binding in a transaction. Ordinary chats have a null `conversations.doll_id`. Every Violet conversation retains its owner, and `dolls.conversation_id` identifies the current conversation. A deferred composite foreign key checks ownership at commit.

[Reset](../../../internal/postgres/dolls.go) locks the binding, checks the expected conversation ID and tries to acquire the same execution lock as chat. It creates a blank conversation and switches the binding atomically. Chat checks the binding again after acquiring the lock. History checks access and reads messages in one database snapshot.

Previous transcripts stay in the database for audits only. New short-term jobs skip those conversations. The global memory cursor still covers both ordinary and Violet chats, including memories captured before a reset.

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
| `memories` | Content, conversation ID, source user sequence and message timestamp |
| `user_snapshot` | Shared tree and global memory cursor |

Inputs and tool events commit individually. The final reply and captured memories commit together. Short transactions serialize appends before allocating memory IDs so the cursor cannot skip an earlier uncommitted ID.

Source · [migrations/0001_init.sql](../../../migrations/0001_init.sql) · [migrations/0002_short_term.sql](../../../migrations/0002_short_term.sql) · [migrations/0003_preferences_and_plans.sql](../../../migrations/0003_preferences_and_plans.sql) · [migrations/0004_history_pages.sql](../../../migrations/0004_history_pages.sql) · [migrations/0005_shared_memory.sql](../../../migrations/0005_shared_memory.sql) · [migrations/0006_retire_preferences.sql](../../../migrations/0006_retire_preferences.sql) · [migrations/0007_retire_plans.sql](../../../migrations/0007_retire_plans.sql)
