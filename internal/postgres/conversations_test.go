package postgres

import (
	"strings"
	"testing"
)

// 同一时间的两条会话、无消息会话和未完成轮次共用一个库，验证翻页和续聊置顶。
func TestConversations(t *testing.T) {
	s, db := integrationStore(t)
	ctx := t.Context()
	_, err := db.Exec(ctx, `
 INSERT INTO conversations SELECT FROM generate_series(1,3);
 INSERT INTO messages(conversation_id,seq,run_id,kind,content,created_at)
 VALUES (1,1,'a','user',jsonb_build_object('text',repeat('问',50)),'2026-01-01'),
 (2,1,'b','user','{"text":" 新一行\n  内容 "}','2026-01-01');`)
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.Conversations(ctx, nil, 0, 1)
	if err != nil || len(p) != 1 || p[0].ID != 2 || p[0].Title != "新一行 内容" {
		t.Fatal(p, err)
	}
	p, err = s.Conversations(ctx, &p[0].UpdatedAt, p[0].ID, 10)
	if err != nil || len(p) != 1 || p[0].Title != strings.Repeat("问", 48) {
		t.Fatal(p, err)
	}
	_, err = db.Exec(ctx, `INSERT INTO messages(conversation_id,seq,run_id,kind,content,created_at)
 VALUES (1,2,'a','assistant_final','{"text":"答"}','2026-01-02')`)
	if err != nil {
		t.Fatal(err)
	}
	p, err = s.Conversations(ctx, nil, 0, 10)
	if err != nil || len(p) != 2 || p[0].ID != 1 {
		t.Fatal(p, err)
	}
}
