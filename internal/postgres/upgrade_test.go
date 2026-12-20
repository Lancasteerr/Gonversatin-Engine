package postgres

import "testing"

// 从引入共享记忆前的版本升级，清理旧表时应保留消息、概要及其进度。
func TestRetirePreferencesAndPlans(t *testing.T) {
	ctx := t.Context()
	store, db := migratedStore(t, "0005_shared_memory.sql", `
 INSERT INTO conversations DEFAULT VALUES;
 INSERT INTO messages(conversation_id,seq,run_id,kind,content) VALUES
 (1,1,'old','user','{"text":"用户"}'),(1,2,'old','assistant_final','{"text":"回复"}');
 INSERT INTO preference_snapshots VALUES (1,2,'[{"key":"style","text":"旧偏好","source_seq":1}]');
 INSERT INTO conversation_plans VALUES (1,'review','计划','active',now()+interval '1 day');
 INSERT INTO short_term_entries VALUES (1,'old',1,2,'概要','dreaming');
 INSERT INTO short_term_progress VALUES (1,2,1);`)
	var kept bool
	err := db.QueryRow(ctx, `SELECT to_regclass('preference_snapshots') IS NULL AND
 to_regclass('conversation_plans') IS NULL AND to_regclass('conversation_active_plans') IS NULL AND
 (SELECT count(*) FROM messages)=2 AND
 EXISTS(SELECT FROM short_term_entries WHERE summary='概要') AND EXISTS(SELECT FROM short_term_progress WHERE through_seq=2)`).Scan(&kept)
	if err != nil || !kept {
		t.Fatal("旧表清理范围错误", err)
	}
	cursor, tree, batch, err := store.DreamBatch(ctx, 8)
	if err != nil || cursor != 0 || len(tree) != 0 || len(batch) != 0 {
		t.Fatal("升级不应回填旧记忆", err)
	}
}

// 已发布的快照可以包含用户自己的计划，删表时应保留节点、来源记忆和消费游标。
func TestRetirePlansKeepsPublishedSnapshot(t *testing.T) {
	ctx := t.Context()
	store, db := migratedStore(t, "0007_retire_plans.sql", `
 INSERT INTO conversations DEFAULT VALUES;
 INSERT INTO messages(conversation_id,seq,run_id,kind,content) VALUES (1,1,'old','user','{"text":"准备面试"}');
 INSERT INTO memories(content,conversation_id,source_seq,observed_at) VALUES ('准备面试',1,1,now());
 UPDATE user_snapshot SET through_memory_id=1,
 nodes='[{"id":"interview","title":"面试","status":"planned","last_active_at":"2026-12-20T00:00:00Z"}]';
 INSERT INTO conversation_plans VALUES (1,'review','仅此会话可见','active',now()+interval '1 day');`)
	var kept bool
	err := db.QueryRow(ctx, `SELECT to_regclass('conversation_plans') IS NULL AND
 EXISTS(SELECT FROM memories WHERE id=1 AND content='准备面试')`).Scan(&kept)
	if err != nil || !kept {
		t.Fatal("删除计划表时应保留来源记忆", err)
	}
	cursor, tree, batch, err := store.DreamBatch(ctx, 8)
	if err != nil || cursor != 1 || len(batch) != 0 || len(tree) != 1 ||
		tree[0].Title != "面试" || tree[0].Status != "planned" {
		t.Fatalf("升级后共享记忆异常: 游标=%d 快照=%+v 新记忆=%+v 错误=%v", cursor, tree, batch, err)
	}
}
