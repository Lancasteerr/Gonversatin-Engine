BEGIN;

-- 长期偏好作业的快照与游标以同一行原子发布。
CREATE TABLE preference_snapshots (
    conversation_id bigint PRIMARY KEY REFERENCES conversations (id),
    through_seq bigint NOT NULL CHECK (through_seq > 0),
    preferences jsonb NOT NULL CHECK (jsonb_typeof(preferences) = 'array'),
    FOREIGN KEY (conversation_id, through_seq) REFERENCES messages (conversation_id, seq)
);

-- 计划以业务写入的状态和截止时间为准。
CREATE TABLE conversation_plans (
    conversation_id bigint NOT NULL REFERENCES conversations (id),
    plan_key text NOT NULL CHECK (btrim(plan_key) <> '' AND octet_length(plan_key) <= 64),
    description text NOT NULL CHECK (btrim(description) <> '' AND octet_length(description) <= 512),
    status text NOT NULL CHECK (status IN ('active', 'completed', 'cancelled')),
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (conversation_id, plan_key)
);

CREATE INDEX conversation_active_plans
    ON conversation_plans (conversation_id, expires_at) WHERE status = 'active';

COMMIT;
