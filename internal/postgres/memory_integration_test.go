package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/dreaming"
	"gonversatin/internal/shortterm"
	"gonversatin/internal/workingcontext"
)

// 添加有稳定 ID 的原始交互，便于检查概要覆盖与真正的 SQL 记录。
func seedTurns(t *testing.T, store *Store, id int64, first, last int) {
	t.Helper()
	err := store.WithRun(t.Context(), id, func(j workingcontext.Journal) error {
		for i := first; i <= last; i++ {
			runID := fmt.Sprintf("run%d", i)
			for _, m := range []conversation.Message{
				{RunID: runID, Kind: conversation.User, Text: "用户原文 " + runID},
				{RunID: runID, Kind: conversation.AssistantFinal, Text: "最终回复 " + runID},
			} {
				if _, err := j.Append(t.Context(), m); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func fakeSummarizer(t *testing.T, label string, calls *int) shortterm.Summarizer {
	t.Helper()
	return shortterm.Summarizer{
		InputTokens: 10000, OutputTokens: 1024, EntryBytes: 240,
		Complete: func(_ context.Context, req conversation.ModelRequest) (conversation.Message, error) {
			*calls++
			if len(req.Tools) != 0 || req.RuntimeContext != "" {
				t.Fatal("概要请求不得带工具或运行时尾注")
			}
			var turns []struct {
				RunID string `json:"run_id"`
				User  string `json:"user"`
			}
			if err := json.Unmarshal([]byte(req.Messages[1].Text), &turns); err != nil {
				return conversation.Message{}, err
			}
			items := make([]map[string]string, 0, len(turns))
			for _, turn := range turns {
				if turn.User != "用户原文 "+turn.RunID {
					t.Fatalf("概要必须从原文生成，输入为 %+v", turn)
				}
				items = append(items, map[string]string{"run_id": turn.RunID, "summary": label + turn.RunID})
			}
			body, err := json.Marshal(items)
			return conversation.Message{Kind: conversation.AssistantFinal, Text: string(body)}, err
		},
	}
}

func TestPostgresRecentMemoryReuseAndDreaming(t *testing.T) {
	store, admin := integrationStore(t)
	ctx := t.Context()
	id, err := store.ResolveConversation(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	seedTurns(t, store, id, 1, 4)
	var calls int
	manager := workingcontext.Manager{
		Store: store, Budget: workingcontext.DefaultBudget(), RuntimeLocation: time.UTC, SystemPrompt: "测试",
		Fallback: shortterm.Fallback{Summarizer: fakeSummarizer(t, "临时概要 ", &calls), Timeout: time.Second, MaxRuns: 2},
	}
	// 小窗口刚好容纳两轮原文，剩余空间用于临时概要。
	manager.Budget = workingcontext.Budget{ContextWindowTokens: 600, OutputTokens: 80, SummaryOutputTokens: 80}
	verify := func(summary string) {
		t.Helper()
		err := manager.WithRun(ctx, id, func(w *workingcontext.WorkingContext) error {
			if _, err := w.Append(ctx, conversation.Message{Kind: conversation.User, Text: "当前输入"}); err != nil {
				return err
			}
			for range 2 {
				req, err := w.Prepare(ctx, nil)
				if err != nil {
					return err
				}
				var combined strings.Builder
				for _, message := range req.Messages {
					combined.WriteString(message.Text + "\n")
				}
				text := combined.String()
				if req.RuntimeContext == "" || !strings.Contains(text, summary+"run1") || !strings.Contains(text, summary+"run2") ||
					!strings.Contains(text, "用户原文 run3") || !strings.Contains(text, "用户原文 run4") ||
					strings.Contains(text, "用户原文 run1") ||
					strings.Contains(text, "运行时参考时间") || strings.Count(text, summary+"run1") != 1 {
					t.Fatalf("近期原文、概要或尾注不正确: %s", text)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	verify("临时概要 ")
	verify("临时概要 ")
	var cursors, count int
	err = admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM short_term_progress WHERE conversation_id = $1),
		(SELECT count(*) FROM short_term_entries WHERE conversation_id = $1 AND source = 'provisional')`, id).Scan(&cursors, &count)
	if err != nil || calls != 1 || count != 2 || cursors != 0 {
		t.Fatalf("临时概要应跨 Run 复用且无需游标: 模型调用=%d 条目=%d 游标=%d 错误=%v", calls, count, cursors, err)
	}

	job := dreaming.ShortTerm{Store: store, Summarizer: fakeSummarizer(t, "后台概要 ", &calls), BatchRuns: 8}
	changed, err := job.Run(ctx, id)
	if err != nil || !changed {
		t.Fatalf("后台发布失败: %v, %v", changed, err)
	}
	err = store.WithRun(ctx, id, func(j workingcontext.Journal) error {
		return j.(*journal).SaveProvisional(ctx, []shortterm.Entry{{RunID: "run1", UserSeq: 1, FinalSeq: 2, Text: "迟到的临时概要"}})
	})
	if err != nil {
		t.Fatal(err)
	}
	verify("后台概要 ")
	err = admin.QueryRow(ctx, `SELECT through_seq FROM short_term_progress WHERE conversation_id = $1`, id).Scan(&cursors)
	if err != nil || cursors != 8 || calls != 2 {
		t.Fatalf("Dreaming 应独立推进到最后完整轮次: 游标=%d 调用=%d 错误=%v", cursors, calls, err)
	}
	changed, err = store.PublishShortTerm(ctx, id, shortterm.Progress{}, []shortterm.Entry{{RunID: "run1", UserSeq: 1, FinalSeq: 2, Text: "过期发布"}})
	if changed || err != nil {
		t.Fatalf("过期发布不应推进: %v, %v", changed, err)
	}
}

func TestPostgresMemoryWindowAndPlans(t *testing.T) {
	store, admin := integrationStore(t)
	ctx := t.Context()
	id, err := store.ResolveConversation(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	seedTurns(t, store, id, 1, 24)
	write := func(entries []shortterm.Entry) {
		t.Helper()
		if err := store.WithRun(ctx, id, func(j workingcontext.Journal) error {
			return j.(*journal).SaveProvisional(ctx, entries)
		}); err != nil {
			t.Fatal(err)
		}
	}
	write([]shortterm.Entry{{RunID: "run1", UserSeq: 1, FinalSeq: 2, Text: "将变旧"}})
	seedTurns(t, store, id, 25, 25)
	write([]shortterm.Entry{{RunID: "run25", UserSeq: 49, FinalSeq: 50, Text: "新概要"}})
	var retained int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM short_term_entries WHERE conversation_id = $1 AND run_id = 'run1'`, id).
		Scan(&retained); err != nil || retained != 1 {
		t.Fatalf("旧临时概要应保留: %d %v", retained, err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	for _, item := range []struct {
		key, status string
		expiry      time.Time
	}{
		{"valid", "active", now.Add(time.Hour)}, {"edge", "active", now}, {"done", "completed", now.Add(time.Hour)},
	} {
		if err := store.SavePlan(ctx, id, conversation.Plan{Key: item.key, Text: item.key, ExpiresAt: item.expiry}, item.status); err != nil {
			t.Fatal(err)
		}
	}
	err = store.WithRun(ctx, id, func(j workingcontext.Journal) error {
		journal := j.(*journal)
		plans, err := journal.ActivePlans(ctx, now, 12)
		if err != nil || len(plans) != 1 || plans[0].Key != "valid" {
			t.Fatalf("时效计划筛选错误: %+v %v", plans, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPostgresDreamingBackfillsOldGap(t *testing.T) {
	store, admin := integrationStore(t)
	ctx := t.Context()
	id, err := store.ResolveConversation(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	seedTurns(t, store, id, 1, 4)
	var calls int
	job := dreaming.ShortTerm{
		Store: store, Summarizer: fakeSummarizer(t, "后台概要 ", &calls), BatchRuns: 8,
	}
	if ok, err := job.Run(ctx, id); err != nil || !ok {
		t.Fatalf("初次整理失败: %v %v", ok, err)
	}
	// 模拟旧数据中缺少一轮正式概要。
	if _, err := admin.Exec(ctx, `DELETE FROM short_term_entries WHERE conversation_id=$1 AND run_id='run1'`, id); err != nil {
		t.Fatal(err)
	}
	pending, err := store.PendingConversations(ctx, false, 10)
	if err != nil || len(pending) != 1 || pending[0] != id {
		t.Fatalf("旧缺口应重新调度: %v %v", pending, err)
	}
	if ok, err := job.Run(ctx, id); err != nil || !ok {
		t.Fatalf("回填失败: %v %v", ok, err)
	}
	var cursor, version, rows int
	err = admin.QueryRow(ctx, `SELECT through_seq, version,
		(SELECT count(*) FROM short_term_entries WHERE conversation_id = $1)
		FROM short_term_progress WHERE conversation_id = $1`, id).Scan(&cursor, &version, &rows)
	if err != nil || cursor != 8 || version != 2 || rows != 4 || calls != 2 {
		t.Fatalf("旧轮次回填只更新版本: 游标=%d 版本=%d 行数=%d 调用=%d 错误=%v", cursor, version, rows, calls, err)
	}
}

func TestPostgresPreferencesUpdateIndependently(t *testing.T) {
	store, admin := integrationStore(t)
	ctx := t.Context()
	id, err := store.ResolveConversation(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	seedTurns(t, store, id, 1, 2)
	job := dreaming.Preferences{
		Store: store, BatchRuns: 1, InputTokens: 10000, OutputTokens: 1024,
		Complete: func(_ context.Context, req conversation.ModelRequest) (conversation.Message, error) {
			body := req.Messages[1].Text
			text := `[{"op":"upsert","key":"learning","text":"用例题学习","source_seq":1}]`
			if strings.Contains(body, "用户原文 run2") {
				text = `[{"op":"upsert","key":"learning","text":"用小项目学习","source_seq":3}]`
			}
			return conversation.Message{Kind: conversation.AssistantFinal, Text: text}, nil
		},
	}
	for range 2 {
		if ok, err := job.Run(ctx, id); err != nil || !ok {
			t.Fatalf("长期偏好发布失败: %v %v", ok, err)
		}
	}
	pending, err := store.PendingConversations(ctx, true, 10)
	if err != nil || len(pending) != 0 {
		t.Fatalf("追平后仍有长期作业: %v %v", pending, err)
	}
	var cursor, shortVersions int
	var content string
	err = admin.QueryRow(ctx, `SELECT through_seq, preferences->0->>'text',
		(SELECT count(*) FROM short_term_progress WHERE conversation_id = $1)
		FROM preference_snapshots WHERE conversation_id = $1`, id).Scan(&cursor, &content, &shortVersions)
	if err != nil || cursor != 4 || content != "用小项目学习" || shortVersions != 0 {
		t.Fatalf("偏好应更新且短期游标独立: %d %s %d %v", cursor, content, shortVersions, err)
	}
}

// 分页越过原有的 24 轮边界，稀疏概要按完成序号衔接。
func TestHistoryPages(t *testing.T) {
	store, _ := integrationStore(t)
	ctx := t.Context()
	id, err := store.ResolveConversation(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	seedTurns(t, store, id, 1, 33)
	// 同一组原文在小窗口只保留 2 轮，扩窗后应跨过两页并完整保留 33 轮。
	for _, tc := range []struct{ window, runs int }{{600, 2}, {32768, 33}} {
		var got workingcontext.Observation
		manager := workingcontext.Manager{
			Store:   store,
			Budget:  workingcontext.Budget{ContextWindowTokens: tc.window, OutputTokens: 80, SummaryOutputTokens: 80},
			Observe: func(stats workingcontext.Observation) { got = stats },
		}
		err = manager.WithRun(ctx, id, func(w *workingcontext.WorkingContext) error {
			req, err := w.Prepare(ctx, nil)
			if err != nil {
				return err
			}
			if len(req.Messages) != 1+2*tc.runs || got.RawRuns != tc.runs || got.RawTokens > tc.window*3/10 || got.SummaryTokens != 0 {
				t.Fatalf("窗口 %d 未按预算选择原文 %+v", tc.window, got)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	err = store.WithRun(ctx, id, func(j workingcontext.Journal) error {
		db := j.(*journal)
		var before int64
		for n := 33; n > 0; {
			page, err := db.RunPage(ctx, before, 8)
			if err != nil || len(page) == 0 {
				t.Fatalf("读取轮次失败 %v", err)
			}
			for _, turn := range page {
				if turn.FinalSeq != int64(2*n) {
					t.Fatal(turn)
				}
				before = turn.FinalSeq
				n--
			}
		}
		if err := db.SaveProvisional(ctx, []shortterm.Entry{{RunID: "run1", UserSeq: 1, FinalSeq: 2, Text: "一"}, {RunID: "run33", UserSeq: 65, FinalSeq: 66, Text: "末"}}); err != nil {
			return err
		}
		gaps, err := db.MissingTurns(ctx, 2, 66, 2)
		if err != nil || len(gaps) != 2 || gaps[0].RunID != "run31" || gaps[1].RunID != "run32" {
			t.Fatalf("近期缺口 %v %v", gaps, err)
		}
		before = 0
		for _, want := range []int64{66, 2} {
			page, err := db.SummaryPage(ctx, before, 1)
			if err != nil || len(page) != 1 || page[0].FinalSeq != want || page[0].CompletedAt.IsZero() {
				t.Fatalf("概要分页 %v %v", page, err)
			}
			before = want
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// 扩窗后概要缺失且临时压缩超时，仍应越过缺口，并在工具循环中保持历史稳定。
func TestHistoryGapAndShrink(t *testing.T) {
	store, _ := integrationStore(t)
	ctx := t.Context()
	id, err := store.ResolveConversation(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	seedTurns(t, store, id, 1, 6)
	err = store.WithRun(ctx, id, func(j workingcontext.Journal) error {
		return j.(*journal).SaveProvisional(ctx, []shortterm.Entry{
			{RunID: "run1", UserSeq: 1, FinalSeq: 2, Text: "早期"},
			{RunID: "run4", UserSeq: 7, FinalSeq: 8, Text: "近期"},
			{RunID: "run5", UserSeq: 9, FinalSeq: 10, Text: "备用"},
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	var calls int
	manager := workingcontext.Manager{Store: store, Budget: workingcontext.Budget{ContextWindowTokens: 600, OutputTokens: 80, SummaryOutputTokens: 80},
		Fallback: shortterm.Fallback{MaxRuns: 2, Timeout: time.Second, Summarizer: shortterm.Summarizer{
			InputTokens: 4096, OutputTokens: 512, Complete: func(context.Context, conversation.ModelRequest) (conversation.Message, error) {
				calls++
				return conversation.Message{}, context.DeadlineExceeded
			},
		}}}
	err = manager.WithRun(ctx, id, func(w *workingcontext.WorkingContext) error {
		for i := range 3 {
			if i == 1 {
				// 把历史可用空间挤压到 150，只能保留两轮原文。
				if _, err := w.Append(ctx, conversation.Message{Kind: conversation.User, Text: strings.Repeat("a", 322)}); err != nil {
					return err
				}
			}
			req, err := w.Prepare(ctx, nil)
			if err != nil {
				return err
			}
			if i == 0 {
				if len(req.Messages) != 6 || !strings.Contains(req.Messages[1].Text, "早期") || !strings.Contains(req.Messages[1].Text, "近期") || strings.Contains(req.Messages[1].Text, "备用") {
					t.Fatalf("跳过缺口后内容异常 %+v", req.Messages)
				}
			} else if len(req.Messages) != 6 || req.Messages[1].RunID != "run5" || req.EstimatedTokens() > 520 {
				t.Fatalf("收缩后原文错误 %+v", req.Messages)
			}
		}
		return nil
	})
	if err != nil || calls != 1 {
		t.Fatalf("只应尝试一次临时压缩 %d %v", calls, err)
	}
}
