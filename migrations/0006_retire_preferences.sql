BEGIN;

-- 旧偏好按会话生效，不导入共享快照。原始消息、短期概要与外部计划继续保留。
DROP TABLE preference_snapshots;

COMMIT;
