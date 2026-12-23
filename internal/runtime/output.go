package runtime

import (
	"gonversatin/internal/conversation"
	"gonversatin/internal/modeloutput"
)

// 只有可信的聊天入口能选择 chatOutput。零值及未知来源均无记忆写入权限。
type outputPolicy uint8

const chatOutput outputPolicy = 1

var chatSchema = modeloutput.MustDefine("chat_final", `{
	"type": "object",
	"properties": {
		"Reply": {"type": "string", "minLength": 1},
		"Memories": {"type": "array", "items": {"type": "string", "minLength": 1}}
	},
	"required": ["Reply", "Memories"],
	"additionalProperties": false
}`)

var replySchema = modeloutput.MustDefine("reply_only", `{
	"type": "object",
	"properties": {"Reply": {"type": "string", "minLength": 1}},
	"required": ["Reply"],
	"additionalProperties": false
}`)

// 协议与消息角色无关，历史概要、快照和运行时尾注同样可能编码为 user。
func (p outputPolicy) schema() *conversation.OutputSchema {
	if p == chatOutput {
		return chatSchema
	}
	return replySchema
}

func (p outputPolicy) prompt() string {
	if p == chatOutput {
		return finalPrompt
	}
	return "完成任务后仅输出包含 Reply 的 JSON 对象。"
}

// 在提交边界再次限定来源，不依赖模型或解析器自觉省略记忆。
func (p outputPolicy) memories(final chatFinal) []string {
	if p != chatOutput || final.CaptureFailed {
		return nil
	}
	return final.Memories
}
