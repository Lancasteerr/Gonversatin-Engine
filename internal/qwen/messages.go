package qwen

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gonversatin/internal/conversation"
)

type chatRequest struct {
	ResponseFormat      *responseFormat `json:"response_format"`
	Model               string          `json:"model"`
	Messages            []chatMessage   `json:"messages"`
	Tools               []chatTool      `json:"tools,omitempty"`
	ToolChoice          string          `json:"tool_choice,omitempty"`
	EnableThinking      bool            `json:"enable_thinking"`
	ReasoningEffort     string          `json:"reasoning_effort,omitempty"`
	Stream              bool            `json:"stream"`
	MaxCompletionTokens int             `json:"max_completion_tokens"`
}

type chatMessage struct {
	Role       string     `json:"role"`
	Content    *string    `json:"content"`
	ToolCalls  []toolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

type chatTool struct {
	Type     string                      `json:"type"`
	Function conversation.ToolDefinition `json:"function"`
}

type toolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function toolFunction `json:"function"`
}

type toolFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// makeRequest 只发送 Qwen 需要的角色和字段，内部序号与 pending 状态留在存储层。
func (c *Client) makeRequest(input conversation.ModelRequest) (chatRequest, error) {
	request := chatRequest{
		Model: c.model, MaxCompletionTokens: input.MaxOutputTokens,
		EnableThinking: c.thinking.Enabled,
		Messages:       make([]chatMessage, 0, len(input.Messages)),
	}
	// 关闭思考时不发送 reasoning_effort，避免服务端按强度重新启用思考。
	if c.thinking.Enabled {
		request.ReasoningEffort = c.thinking.Effort
	}
	// 所有生产任务都必须声明协议，缺失时禁止退回自由文本。
	format, err := makeFormat(input.OutputSchema)
	if err != nil {
		return chatRequest{}, err
	}
	request.ResponseFormat = format
	for _, message := range input.Messages {
		encoded := chatMessage{Content: &message.Text}
		switch message.Kind {
		case conversation.System, conversation.User:
			encoded.Role = string(message.Kind)
		case conversation.AssistantFinal:
			encoded.Role = "assistant"
		case conversation.AssistantToolCalls:
			encoded.Role = "assistant"
			if message.Text == "" {
				encoded.Content = nil
			}
			for _, call := range message.ToolCalls {
				encoded.ToolCalls = append(encoded.ToolCalls, toolCall{
					ID: call.ID, Type: "function", Function: toolFunction{Name: call.Name, Arguments: call.Arguments},
				})
			}
		case conversation.ToolReceipt:
			if message.Receipt == nil {
				return chatRequest{}, errors.New("工具回执内容缺失")
			}
			receipt := message.Receipt
			content := fmt.Sprintf("来源=%s 状态=%s\n%s", receipt.Source, receipt.Status, receipt.Content)
			encoded = chatMessage{Role: "tool", Content: &content, ToolCallID: receipt.CallID}
		default:
			return chatRequest{}, fmt.Errorf("不支持的消息类型 %q", message.Kind)
		}
		request.Messages = append(request.Messages, encoded)
	}
	if input.RuntimeContext != "" {
		request.Messages = append(request.Messages, chatMessage{Role: "user", Content: &input.RuntimeContext})
	}
	for _, definition := range input.Tools {
		request.Tools = append(request.Tools, chatTool{Type: "function", Function: definition})
	}
	if len(request.Tools) > 0 {
		request.ToolChoice = "auto"
	}
	return request, nil
}

func decodeResponse(data []byte) (conversation.Message, error) {
	var response struct {
		Choices []struct {
			FinishReason string      `json:"finish_reason"`
			Message      chatMessage `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return conversation.Message{}, fmt.Errorf("解码 Qwen 响应: %w", err)
	}
	if len(response.Choices) != 1 || response.Choices[0].Message.Role != "assistant" {
		return conversation.Message{}, errors.New("Qwen 未返回有效的 assistant 响应")
	}
	choice := response.Choices[0]
	answer := conversation.Message{}
	if choice.Message.Content != nil {
		answer.Text = *choice.Message.Content
	}
	switch choice.FinishReason {
	case "stop":
		if len(choice.Message.ToolCalls) != 0 || strings.TrimSpace(answer.Text) == "" {
			return conversation.Message{}, errors.New("Qwen 最终回复格式不一致")
		}
		answer.Kind = conversation.AssistantFinal
	case "tool_calls":
		if len(choice.Message.ToolCalls) == 0 {
			return conversation.Message{}, errors.New("Qwen 返回了空工具批次")
		}
		answer.Kind = conversation.AssistantToolCalls
		for _, call := range choice.Message.ToolCalls {
			if call.Type != "function" || call.Function.Name == "" {
				return conversation.Message{}, errors.New("Qwen 返回了无效的函数调用")
			}
			answer.ToolCalls = append(answer.ToolCalls, conversation.ToolCall{
				ID: call.ID, Name: call.Function.Name, Arguments: call.Function.Arguments,
			})
		}
	case "length":
		return conversation.Message{}, errors.New("Qwen 输出被截断")
	default:
		return conversation.Message{}, fmt.Errorf("Qwen 未正常结束: %q", choice.FinishReason)
	}
	return answer, nil
}
