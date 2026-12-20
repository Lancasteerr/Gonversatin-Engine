package postgres

import (
	"testing"

	"github.com/jackc/pgx/v5"
)

// 旧版共享同一份消息表，删除偏好时不能连带清理其他会话数据。
func TestRetirePreferences(t *testing.T) {
	ctx := t.Context()
	store, db := migratedStore(t, func(conn *pgx.Conn) {
		_, err := conn.Exec(ctx, `
 INSERT INTO conversations DEFAULT VALUES;
 INSERT INTO messages(conversation_id,seq,run_id,kind,content) VALUES
 (1,1,'old','user','{"text":"用户"}'),(1,2,'old','assistant_final','{"text":"回复"}');
 INSERT INTO preference_snapshots VALUES (1,2,'[{"key":"style","text":"旧偏好","source_seq":1}]');
 INSERT INTO conversation_plans VALUES (1,'review','计划','active',now()+interval '1 day');
 INSERT INTO short_term_entries VALUES (1,'old',1,2,'概要','dreaming');
 INSERT INTO short_term_progress VALUES (1,2,1);`)
		if err != nil {
			t.Fatal(err)
		}
	})
	var kept bool
	err := db.QueryRow(ctx, `SELECT to_regclass('preference_snapshots') IS NULL AND
 (SELECT count(*) FROM messages)=2 AND EXISTS(SELECT FROM conversation_plans WHERE description='计划') AND
 EXISTS(SELECT FROM short_term_entries WHERE summary='概要') AND EXISTS(SELECT FROM short_term_progress WHERE through_seq=2)`).Scan(&kept)
	if err != nil || !kept {
		t.Fatal("旧表清理范围错误", err)
	}
	cursor, tree, batch, err := store.DreamBatch(ctx, 8)
	if err != nil || cursor != 0 || len(tree) != 0 || len(batch) != 0 {
		t.Fatal("升级不应回填旧记忆", err)
	}
}
