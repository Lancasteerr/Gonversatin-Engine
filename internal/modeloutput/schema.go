package modeloutput

import (
	"bytes"
	"encoding/json"

	"gonversatin/internal/conversation"
)

// MustDefine 只用于包初始化时的静态协议。去掉排版空白，让预算与发送的定义一致。
func MustDefine(name, definition string) *conversation.OutputSchema {
	var compact bytes.Buffer
	if err := json.Compact(&compact, []byte(definition)); err != nil {
		panic("无效的内置输出协议 " + name + ": " + err.Error())
	}
	return &conversation.OutputSchema{Name: name, Schema: compact.Bytes()}
}
