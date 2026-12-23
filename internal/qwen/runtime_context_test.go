package qwen

import (
	"testing"

	"gonversatin/internal/conversation"
)

func TestRequestEndsWithRuntimeContextAfterToolReceipt(t *testing.T) {
	input := conversation.ModelRequest{
		OutputSchema: &conversation.OutputSchema{Name: "test", Schema: []byte(`{"type":"object"}`)},
		Messages: []conversation.Message{
			{Kind: conversation.User, Text: "用户问题"},
			{Kind: conversation.AssistantToolCalls, ToolCalls: []conversation.ToolCall{{ID: "a", Name: "tool", Arguments: "{}"}}},
			{Kind: conversation.ToolReceipt, Receipt: &conversation.Receipt{CallID: "a", Status: conversation.Succeeded}},
		},
		RuntimeContext: "运行时参考时间 2026-12-07 10:00 +0800",
	}
	client := Client{model: "test"}
	request, err := client.makeRequest(input)
	if err != nil {
		t.Fatal(err)
	}
	got := request.Messages
	if len(got) != 4 || got[2].Role != "tool" || got[2].ToolCallID != "a" ||
		got[3].Content == nil || *got[3].Content != input.RuntimeContext {
		t.Fatalf("尾注应在工具回执之后: %+v", got)
	}
}
