BEGIN;

-- 用最终回复定位完整 Run，避免每次请求扫描旧消息。
CREATE INDEX messages_final_by_conversation
    ON messages (conversation_id, seq DESC) WHERE kind = 'assistant_final';
CREATE INDEX messages_by_run
    ON messages (conversation_id, run_id, seq);

-- 临时和后台概要使用同一主键，背景发布后不会出现两条概要。
CREATE TABLE short_term_entries (
    conversation_id bigint NOT NULL,
    run_id text NOT NULL CHECK (run_id <> ''),
    user_seq bigint NOT NULL CHECK (user_seq > 0),
    final_seq bigint NOT NULL CHECK (final_seq > user_seq),
    summary text NOT NULL CHECK (btrim(summary) <> ''),
    source text NOT NULL CHECK (source IN ('provisional', 'dreaming')),
    PRIMARY KEY (conversation_id, run_id),
    FOREIGN KEY (conversation_id, user_seq) REFERENCES messages (conversation_id, seq),
    FOREIGN KEY (conversation_id, final_seq) REFERENCES messages (conversation_id, seq)
);

CREATE TABLE short_term_progress (
    conversation_id bigint PRIMARY KEY REFERENCES conversations (id),
    through_seq bigint NOT NULL CHECK (through_seq > 0),
    version bigint NOT NULL CHECK (version > 0),
    FOREIGN KEY (conversation_id, through_seq) REFERENCES messages (conversation_id, seq)
);

COMMIT;
