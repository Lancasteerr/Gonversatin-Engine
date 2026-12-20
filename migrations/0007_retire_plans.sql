BEGIN;

-- 永久删除会话计划及其索引，避免把会话私有数据导入共享快照。
DROP TABLE conversation_plans;

COMMIT;
