BEGIN;

CREATE TABLE conversations (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- 原始消息只追加。回执关联字段从 JSONB 提取，便于校验引用和去重。
CREATE TABLE messages (
    conversation_id bigint NOT NULL REFERENCES conversations (id),
    seq bigint NOT NULL CHECK (seq > 0),
    run_id text NOT NULL CHECK (run_id <> ''),
    kind text NOT NULL CHECK (kind IN ('user', 'assistant_tool_calls', 'tool_receipt', 'assistant_final')),
    content jsonb NOT NULL CHECK (jsonb_typeof(content) = 'object'),
    created_at timestamptz NOT NULL DEFAULT now(),
    assistant_seq bigint GENERATED ALWAYS AS ((content -> 'receipt' ->> 'assistant_seq')::bigint) STORED,
    call_id text GENERATED ALWAYS AS (content -> 'receipt' ->> 'call_id') STORED,
    PRIMARY KEY (conversation_id, seq),
    FOREIGN KEY (conversation_id, assistant_seq) REFERENCES messages (conversation_id, seq),
    CHECK (CASE WHEN kind = 'tool_receipt'
        THEN assistant_seq IS NOT NULL AND assistant_seq < seq AND call_id IS NOT NULL AND call_id <> ''
             AND COALESCE(content -> 'receipt' ->> 'source' IN ('tool', 'runtime'), false)
        ELSE assistant_seq IS NULL AND call_id IS NULL
    END)
);

CREATE UNIQUE INDEX messages_tool_receipt_key
    ON messages (conversation_id, assistant_seq, call_id) WHERE kind = 'tool_receipt';

-- 摘要只覆盖已提交的历史前缀。游标为零时从首条原始消息加载。
CREATE TABLE context_states (
    conversation_id bigint PRIMARY KEY REFERENCES conversations (id),
    summary text NOT NULL,
    compacted_until_seq bigint NOT NULL CHECK (compacted_until_seq > 0),
    summary_tokens integer NOT NULL CHECK (summary_tokens >= 0),
    version bigint NOT NULL CHECK (version > 0),
    updated_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (conversation_id, compacted_until_seq) REFERENCES messages (conversation_id, seq)
);

COMMIT;
