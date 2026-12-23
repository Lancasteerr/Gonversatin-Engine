package conversation

import (
	"encoding/json"
	"testing"
)

// 同一请求会在选择历史前后多次估算，协议只应计入一次。
func TestOutputSchemaBudget(t *testing.T) {
	request := ModelRequest{Messages: []Message{{Text: "你好"}}, Tools: []ToolDefinition{{Name: "multiply"}}}
	base := request.EstimatedTokens()
	schema := &OutputSchema{Name: "chat_final", Schema: json.RawMessage(`{"type":"object","description":"回复"}`)}
	request.OutputSchema = schema
	want := base + 96 + len(schema.Name) + len(schema.Schema)
	for range 2 {
		if got := request.EstimatedTokens(); got != want {
			t.Fatalf("包含输出协议的预算为 %d，期望 %d", got, want)
		}
	}
	request.OutputSchema = nil
	if request.EstimatedTokens() != base {
		t.Fatal("未指定协议时不应预留额外开销")
	}
}
