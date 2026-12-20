package postgres

import (
	"errors"
	"strings"
	"testing"

	"gonversatin/internal/workingcontext"
)

// 覆盖跨会话同名 run、未完成轮次、超长原文和执行中的并发读取。
func TestTranscript(t *testing.T) {
	s, db := integrationStore(t)
	ctx := t.Context()
	if _, err := s.Transcript(ctx, 1, 0, 1); !errors.Is(err, ErrConversationMissing) {
		t.Fatal(err)
	}
	_, err := db.Exec(ctx, `
 INSERT INTO conversations SELECT FROM generate_series(1,3);
 INSERT INTO messages(conversation_id,seq,run_id,kind,content) VALUES
 (1,1,'a','user','{"text":"第一轮"}'),
 (1,2,'a','assistant_final',jsonb_build_object('text',repeat('答',9000))),
 (1,3,'b','user','{"text":"第二轮"}'),
 (2,1,'b','user','{"text":"另一个会话"}')`)
	if err != nil {
		t.Fatal(err)
	}
	if p, err := s.Transcript(ctx, 3, 0, 1); err != nil || len(p) != 0 {
		t.Fatal(p, err)
	}
	err = s.WithRun(ctx, 1, func(workingcontext.Journal) error {
		p, err := s.Transcript(ctx, 1, 0, 1)
		if err != nil || len(p) != 1 || p[0].User != "第二轮" || p[0].Reply != nil {
			t.Fatal(p, err)
		}
		p, err = s.Transcript(ctx, 1, p[0].Seq, 2)
		if err != nil || len(p) != 1 || p[0].Reply == nil || *p[0].Reply != strings.Repeat("答", 9000) {
			t.Fatal("原文或分页不完整", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
