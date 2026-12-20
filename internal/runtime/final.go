package runtime

import (
	"encoding/json"
	"errors"
	"strings"
)

// 只约束聊天的最终输出，工具调用、短期概要和 DreamRun 各自使用独立协议。
const finalPrompt = `需要工具时照常调用。完成任务后只输出一个 JSON 对象 {"Reply":"完整的用户回复","Memories":[]}，不要包裹代码围栏。结合上下文从本轮用户显式或隐含的信息提炼有助于未来会话的偏好、事实、进展或更正。Memories 每项为独立可懂的短句，写清对象、原因和适用范围。勿记录一次性请求、秘密、猜测或用户未采纳的建议。无新信息时返回空数组。`

var errInvalidReply = errors.New("无法从最终输出中可靠提取 Reply")

type chatFinal struct {
	Reply         string
	Memories      []string
	CaptureFailed bool
}

// 先隔离回复再校验记忆。任何一条记忆损坏都丢弃整批，不把原始输出带进错误或历史。
func parseFinal(text string) (chatFinal, error) {
	var raw struct {
		Reply    string
		Memories json.RawMessage
	}
	if json.Unmarshal([]byte(text), &raw) != nil || strings.TrimSpace(raw.Reply) == "" || strings.ContainsRune(raw.Reply, 0) {
		return chatFinal{}, errInvalidReply
	}
	result := chatFinal{Reply: raw.Reply}
	var items []string
	if json.Unmarshal(raw.Memories, &items) != nil || items == nil {
		result.CaptureFailed = true
		return result, nil
	}
	for i, item := range items {
		items[i] = strings.TrimSpace(item)
		if items[i] == "" || strings.ContainsRune(item, 0) {
			result.CaptureFailed = true
			return result, nil
		}
	}
	result.Memories = items
	return result, nil
}
