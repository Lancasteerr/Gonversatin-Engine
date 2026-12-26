BEGIN;

CREATE TABLE dolls (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    conversation_id bigint NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- 单用户库只允许一个 Doll，当前会话由 conversation_id 唯一确定。
CREATE UNIQUE INDEX dolls_single_user ON dolls ((true));

-- 旧数据及普通新对话的归属均为空。重置只切换指向，历史归属保持不变。
ALTER TABLE conversations
    ADD COLUMN doll_id bigint REFERENCES dolls (id),
    ADD UNIQUE (doll_id, id);

-- 首次初始化要先创建两端再绑定，提交时检查当前会话必须属于这个 Doll。
ALTER TABLE dolls ADD FOREIGN KEY (id, conversation_id)
    REFERENCES conversations (doll_id, id) DEFERRABLE INITIALLY DEFERRED;

COMMIT;
