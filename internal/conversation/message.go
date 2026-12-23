package conversation

import "encoding/json"

// Kind 区分持久化事件；工具回执与说明使用同一种消息类型。
type Kind string

const (
	System             Kind = "system"
	User               Kind = "user"
	AssistantToolCalls Kind = "assistant_tool_calls"
	ToolReceipt        Kind = "tool_receipt"
	AssistantFinal     Kind = "assistant_final"
)

// Message 同时用于原始历史和模型上下文。内存生成的消息没有数据库序号。
type Message struct {
	Seq       int64      `json:"-"`
	RunID     string     `json:"-"`
	Kind      Kind       `json:"-"`
	Text      string     `json:"text,omitempty"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	Receipt   *Receipt   `json:"receipt,omitempty"`
}

// ToolCall 保留模型给出的参数原文。Pending 是追加调用时的初始状态。
type ToolCall struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
	Pending   bool   `json:"pending,omitempty"`
}

type ReceiptSource string
type ReceiptStatus string

const (
	FromTool     ReceiptSource = "tool"
	FromRuntime  ReceiptSource = "runtime"
	FromRecovery ReceiptSource = "runtime_recovery"

	Succeeded   ReceiptStatus = "succeeded"
	Failed      ReceiptStatus = "failed"
	Unconfirmed ReceiptStatus = "unconfirmed"
)

// Receipt 用 assistant 序号和原始调用 ID 定位同一会话中的某次调用。
type Receipt struct {
	AssistantSeq int64         `json:"assistant_seq"`
	CallID       string        `json:"call_id"`
	Source       ReceiptSource `json:"source"`
	Status       ReceiptStatus `json:"status"`
	Content      string        `json:"content"`
	// ResultTooLarge 表示结果无法交付，Status 仍记录实际执行状态。
	ResultTooLarge bool `json:"result_too_large,omitempty"`
}

// ToolResult 由执行器给出。连接中断等无法确认的返回使用 Unconfirmed。
type ToolResult struct {
	Status  ReceiptStatus
	Content string
}

// ToolDefinition 在工具注册表、预算计算和模型适配器之间共享。
type ToolDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

// OutputSchema 由任务提供，描述最终正文，不限制工具调用的中间消息。
// 同一任务可跨请求复用只读定义，Schema 使用紧凑的 JSON 对象。
type OutputSchema struct {
	Name   string
	Schema json.RawMessage
}

type ModelRequest struct {
	OutputSchema    *OutputSchema
	Messages        []Message
	Tools           []ToolDefinition
	MaxOutputTokens int
	// RuntimeContext 是请求尾注，不属于原始消息或摘要输入。
	RuntimeContext string
}
