package conversation

// EstimatedTokens 按 UTF-8 字节和消息封装估算，服务商实际计数可能不同。
func (request ModelRequest) EstimatedTokens() int {
	tokens := 16
	for _, message := range request.Messages {
		tokens += message.EstimatedTokens()
	}
	if request.RuntimeContext != "" {
		tokens += Message{Text: request.RuntimeContext}.EstimatedTokens()
	}
	// 为输出格式的字段名和严格模式等封装预留空间，不改变单条事件的开销。
	if schema := request.OutputSchema; schema != nil {
		tokens += 96 + len(schema.Name) + len(schema.Schema)
	}
	for _, tool := range request.Tools {
		tokens += 24 + len(tool.Name) + len(tool.Description) + len(tool.Parameters)
	}
	return tokens
}

func (message Message) EstimatedTokens() int {
	tokens := 16 + len(message.Text)
	for _, call := range message.ToolCalls {
		tokens += 24 + len(call.ID) + len(call.Name) + len(call.Arguments)
	}
	if receipt := message.Receipt; receipt != nil {
		tokens += 24 + len(receipt.CallID) + len(receipt.Source) + len(receipt.Status) + len(receipt.Content)
	}
	return tokens
}

// ClipText 给后台读取旧原文的整理请求单独设上限，保留完整 UTF-8 字符。
func ClipText(text string, bytes int) string {
	if len(text) <= bytes {
		return text
	}
	// 截断点位于多字节字符内部时，退到该字符的起点。
	i := bytes
	for i > 0 && text[i]&0xc0 == 0x80 {
		i--
	}
	return text[:i]
}
