package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"gonversatin/internal/conversation"
)

type registration struct {
	definition conversation.ToolDefinition
	execute    func(context.Context, string) conversation.ToolResult
}

// Registry 从同一注册项生成模型定义并分发调用，避免两份工具名单走散。
type Registry struct {
	entries []registration
}

func NewRegistry() Registry {
	return Registry{entries: []registration{{
		definition: conversation.ToolDefinition{
			Name:        "multiply",
			Description: "计算两个 32 位整数的乘积。",
			Parameters: json.RawMessage(`{
				"type":"object",
				"properties":{"a":{"type":"integer"},"b":{"type":"integer"}},
				"required":["a","b"],"additionalProperties":false
			}`),
		},
		execute: multiply,
	}}}
}

func (r Registry) Definitions() []conversation.ToolDefinition {
	definitions := make([]conversation.ToolDefinition, 0, len(r.entries))
	for _, entry := range r.entries {
		definitions = append(definitions, entry.definition)
	}
	return definitions
}

func (r Registry) Execute(ctx context.Context, call conversation.ToolCall) conversation.ToolResult {
	for _, entry := range r.entries {
		if entry.definition.Name == call.Name {
			return entry.execute(ctx, call.Arguments)
		}
	}
	return conversation.ToolResult{Status: conversation.Failed, Content: "工具未注册"}
}

// multiply 使用确定性的本地计算验证工具闭环，输入相乘后总能装入 int64。
func multiply(_ context.Context, arguments string) conversation.ToolResult {
	var input struct {
		A *int32 `json:"a"`
		B *int32 `json:"b"`
	}
	if err := json.Unmarshal([]byte(arguments), &input); err != nil || input.A == nil || input.B == nil {
		return conversation.ToolResult{Status: conversation.Failed, Content: "参数 a 和 b 必须是 32 位整数"}
	}
	return conversation.ToolResult{
		Status:  conversation.Succeeded,
		Content: fmt.Sprintf(`{"product":%d}`, int64(*input.A)*int64(*input.B)),
	}
}
