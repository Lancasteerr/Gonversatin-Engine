package shortterm

import (
	"context"
	"strings"
	"testing"

	"gonversatin/internal/conversation"
)

// 允许模型调整输出顺序，最终仍须按输入顺序推进游标。
func TestSummaryProtocol(t *testing.T) {
	turns := []conversation.Turn{{RunID: "a", FinalSeq: 2}, {RunID: "b", FinalSeq: 4}}
	long := strings.Repeat("字", 60)
	s := Summarizer{EntryBytes: DefaultEntryBytes, InputTokens: 4096, OutputTokens: 512}
	s.Complete = func(_ context.Context, req conversation.ModelRequest) (conversation.Message, error) {
		if req.OutputSchema != summarySchema || len(req.Tools) != 0 {
			t.Fatal("概要请求协议错误")
		}
		return conversation.Message{Kind: conversation.AssistantFinal, Text: `{"Summaries":[{"run_id":"b","summary":"后"},{"run_id":"a","summary":"` + long + `"}]}`}, nil
	}
	got, err := s.Generate(t.Context(), turns)
	if err != nil || len(got) != 2 || got[0].Text != long || got[1].FinalSeq != 4 {
		t.Fatal(got, err)
	}
	for _, raw := range []string{
		`[{"run_id":"a","summary":"a"}]`,
		`{"Summaries":[]}`, `{"Summaries":null}`,
		`{"Summaries":[{"run_id":"a","summary":"` + long + `字"}]}`,
		`{"Summaries":[{"run_id":"a","summary":"x\u0000"}]}`,
		`{"Summaries":[{"run_id":"a","summary":"x","user":"u"}]}`,
		`{"Summaries":[{"run_id":"a","summary":"x","summary":"y"}]}`,
		`{"Summaries":[{"run_id":"a","summary":"x"}],"extra":1}`,
		`{"Summaries":[{"run_id":"b","summary":"x"}]}`,
		"```json\n{\"Summaries\":[{\"run_id\":\"a\",\"summary\":\"x\"}]}\n```",
	} {
		if _, err := s.decode(raw, turns[:1]); err == nil {
			t.Errorf("错误地接受 %s", raw)
		}
	}
	for _, raw := range []string{`{"Summaries":[{"run_id":"a","summary":"a"}]}`, `{"Summaries":[{"run_id":"a","summary":"a"},{"run_id":"a","summary":"b"}]}`} {
		if _, err := s.decode(raw, turns); err == nil {
			t.Error("未拒绝遗漏或重复的轮次")
		}
	}
	s.EntryBytes = 2
	if _, err := s.decode(`{"Summaries":[{"run_id":"a","summary":"字"}]}`, turns[:1]); err == nil {
		t.Fatal("未检查字节上限")
	}
}

func TestSummarySchemaBudget(t *testing.T) {
	s := Summarizer{InputTokens: 4096}
	turns := []conversation.Turn{{RunID: "a"}}
	req, _, err := s.request(turns)
	if err != nil {
		t.Fatal(err)
	}
	s.InputTokens = req.EstimatedTokens() - 1
	if _, _, err := s.request(turns); err == nil {
		t.Fatal("超过输入预算仍然发起请求")
	}
}
