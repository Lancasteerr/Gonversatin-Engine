-- 按会话、完成序号读取已有概要，避免扫描缺失概要的轮次。
CREATE INDEX short_term_by_final ON short_term_entries (conversation_id, final_seq DESC);
