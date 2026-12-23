// Package modeloutput 只处理模型正文的 JSON 边界，字段含义由各任务校验。
package modeloutput

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"unicode/utf8"
)

// ErrInvalid 不携带生成内容，避免向日志或用户泄露内部字段。
var ErrInvalid = errors.New("模型正文不符合输出 Schema")

// Object 保留精确键名，拒绝额外字段、尾随文本和多段 JSON。
// 缺失或重复字段的取值均为 nil，调用方解码时可独立决定整轮失败或仅放弃该字段。
func Object(data []byte, allowed ...string) (map[string]json.RawMessage, error) {
	if !utf8.Valid(data) || !json.Valid(data) {
		return nil, ErrInvalid
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if token, err := dec.Token(); err != nil || token != json.Delim('{') {
		return nil, ErrInvalid
	}
	fields := make(map[string]json.RawMessage, len(allowed))
	for dec.More() {
		token, err := dec.Token()
		key, ok := token.(string)
		if err != nil || !ok || !slices.Contains(allowed, key) {
			return nil, ErrInvalid
		}
		var value json.RawMessage
		if dec.Decode(&value) != nil {
			return nil, ErrInvalid
		}
		if _, duplicate := fields[key]; duplicate {
			value = nil
		}
		fields[key] = value
	}
	return fields, nil
}
