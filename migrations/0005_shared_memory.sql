BEGIN;

-- 来源按会话定位，消费顺序使用跨会话的全局序号。
CREATE TABLE memories (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    content text NOT NULL CHECK (btrim(content) <> ''),
    conversation_id bigint NOT NULL,
    source_seq bigint NOT NULL,
    observed_at timestamptz NOT NULL,
    FOREIGN KEY (conversation_id, source_seq) REFERENCES messages (conversation_id, seq)
);

-- 单账号只有一行，发布快照和推进游标共用同一条更新语句。
CREATE TABLE user_snapshot (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    through_memory_id bigint NOT NULL DEFAULT 0 CHECK (through_memory_id >= 0),
    nodes jsonb NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(nodes) = 'array')
);
INSERT INTO user_snapshot DEFAULT VALUES;

COMMIT;
