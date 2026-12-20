package web

import (
	"encoding/json"
	"testing"

	"gonversatin/internal/conversation"
)

// 相同的 ID 可以出现在不同批次；原始参数与回执内容都不能传给页面。
func TestToolStatuses(t *testing.T) {
	batch := func(seq int64, ids ...string) conversation.Message {
		m := conversation.Message{Seq: seq, Kind: conversation.AssistantToolCalls}
		for _, id := range ids {
			m.ToolCalls = append(m.ToolCalls, conversation.ToolCall{ID: id, Name: "multiply", Arguments: "private", Pending: true})
		}
		return m
	}
	receipt := func(seq int64, id string, status conversation.ReceiptStatus) conversation.Message {
		return conversation.Message{Kind: conversation.ToolReceipt, Receipt: &conversation.Receipt{AssistantSeq: seq, CallID: id, Status: status, Content: "private"}}
	}
	got := toolStatuses([]conversation.Message{
		batch(2, "a", "b"), receipt(2, "b", conversation.Failed), receipt(2, "a", conversation.Succeeded),
		batch(5, "a", "c"), receipt(5, "c", conversation.Unconfirmed),
	})
	data, err := json.Marshal(got)
	want := `[{"name":"multiply","status":"succeeded"},{"name":"multiply","status":"failed"},{"name":"multiply","status":"unconfirmed"},{"name":"multiply","status":"unconfirmed"}]`
	if err != nil || string(data) != want {
		t.Fatal(string(data), err)
	}
}
