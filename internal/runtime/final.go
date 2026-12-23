package runtime

import (
	"encoding/json"
	"strings"

	"gonversatin/internal/modeloutput"
)

// 只约束聊天的最终输出，工具调用、短期概要和 DreamRun 各自使用独立协议。
const finalPrompt = `需要工具时照常调用。完成任务后只输出一个 JSON 对象 {"Reply":"完整的用户回复","Memories":[]}，不要包裹代码围栏。结合上下文从本轮用户显式或隐含的信息提炼有助于未来会话的偏好、事实、进展或更正。Memories 每项为独立可懂的短句，写清对象、原因和适用范围。勿记录一次性请求、秘密、猜测或用户未采纳的建议。无新信息时返回空数组。`

type chatFinal struct {
	Reply         string
	Memories      []string
	CaptureFailed bool
}

// 先隔离回复再校验记忆。任何一条记忆损坏都丢弃整批，不把原始输出带进错误或历史。
func (p outputPolicy) parseFinal(text string) (chatFinal, error) {
	keys := []string{"Reply"}
	if p == chatOutput {
		keys = append(keys, "Memories")
	}
	fields, err := modeloutput.Object([]byte(text), keys...)
	var result chatFinal
	if err != nil || json.Unmarshal(fields["Reply"], &result.Reply) != nil ||
		strings.TrimSpace(result.Reply) == "" || strings.ContainsRune(result.Reply, 0) {
		return chatFinal{}, modeloutput.ErrInvalid
	}
	if p != chatOutput {
		return result, nil
	}
	var items []string
	if json.Unmarshal(fields["Memories"], &items) != nil || items == nil {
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
