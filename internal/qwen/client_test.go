package qwen

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gonversatin/internal/conversation"
)

// HTTP 夹具核对协议字段，并覆盖工具调用、最终回复和截断三种出口。
func TestChatCompletions(t *testing.T) {
	responses := []string{
		`{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","content":"先计算","tool_calls":[{"id":"call-a","type":"function","function":{"name":"multiply","arguments":"{\"a\":2,\"b\":3}"}}]}}]}`,
		`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{}"}}]}`,
		`{"choices":[{"finish_reason":"length","message":{"role":"assistant","content":"部分文本"}}]}`,
	}
	requests := make(chan chatRequest, len(responses))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/compatible-mode/v1/chat/completions" ||
			r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("不正确的 Qwen HTTP 请求: %s %s", r.Method, r.URL.Path)
		}
		var payload chatRequest
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("请求不是有效的 JSON: %v", err)
		}
		fmt.Fprint(w, responses[len(requests)])
		requests <- payload
	}))
	defer server.Close()
	client, err := New(server.URL+"/compatible-mode/v1", "test-key", "qwen4-max", Thinking{Enabled: true, Effort: "low"})
	if err != nil {
		t.Fatal(err)
	}
	request := conversation.ModelRequest{
		OutputSchema:    &conversation.OutputSchema{Name: "test", Schema: json.RawMessage(`{"type":"object"}`)},
		Messages:        []conversation.Message{{Kind: conversation.User, Text: "计算 2×3"}},
		Tools:           []conversation.ToolDefinition{{Name: "multiply", Parameters: json.RawMessage(`{"type":"object"}`)}},
		MaxOutputTokens: 256,
	}
	batch, err := client.Complete(context.Background(), request)
	if err != nil || batch.Kind != conversation.AssistantToolCalls || batch.Text != "先计算" ||
		len(batch.ToolCalls) != 1 || batch.ToolCalls[0].ID != "call-a" {
		t.Fatalf("没有保留完整工具批次: %+v, %v", batch, err)
	}
	request.Messages = append(request.Messages, batch, conversation.Message{
		Kind: conversation.ToolReceipt, Receipt: &conversation.Receipt{
			CallID: "call-a", Source: conversation.FromRecovery, Status: conversation.Unconfirmed, Content: "未收到回执",
		},
	})
	answer, err := client.Complete(context.Background(), request)
	if err != nil || answer.Kind != conversation.AssistantFinal || answer.Text != "{}" {
		t.Fatalf("最终回复不正确: %+v, %v", answer, err)
	}
	if _, err := client.Complete(context.Background(), request); err == nil || !strings.Contains(err.Error(), "截断") {
		t.Fatalf("截断响应应报错，得到 %v", err)
	}
	first, second := <-requests, <-requests
	if !first.EnableThinking || first.ReasoningEffort != "low" || !second.EnableThinking || second.ReasoningEffort != "low" {
		t.Fatal("工具回执前后都应使用低强度思考")
	}
	if first.Model != "qwen4-max" || first.Stream || first.ToolChoice != "auto" || first.MaxCompletionTokens != 256 {
		t.Fatalf("模型配置不正确: %+v", first)
	}
	if got := second.Messages[2]; got.Role != "tool" || got.ToolCallID != "call-a" || got.Content == nil ||
		!strings.Contains(*got.Content, "runtime_recovery") {
		t.Fatalf("工具回执编码不正确: %+v", got)
	}
}
