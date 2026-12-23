package shortterm

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"gonversatin/internal/conversation"
	"gonversatin/internal/modeloutput"
)

// 轮次归属依赖本次选出的输入前缀，在本地校验，不把历史 ID 固化在协议中。
var summarySchema = modeloutput.MustDefine("short_term", `{
	"type": "object",
	"properties": {
		"Summaries": {
			"type": "array", "minItems": 1,
			"items": {
				"type": "object",
				"properties": {
					"run_id": {"type": "string", "minLength": 1},
					"summary": {"type": "string", "minLength": 1, "maxLength": 60}
				},
				"required": ["run_id", "summary"],
				"additionalProperties": false
			}
		}
	},
	"required": ["Summaries"],
	"additionalProperties": false
}`)

func (s Summarizer) decode(text string, turns []conversation.Turn) ([]Entry, error) {
	root, err := modeloutput.Object([]byte(text), "Summaries")
	var items []json.RawMessage
	if err != nil || json.Unmarshal(root["Summaries"], &items) != nil || len(items) == 0 {
		return nil, modeloutput.ErrInvalid
	}
	if len(items) != len(turns) {
		return nil, errors.New("概要轮数与输入不一致")
	}
	byRun := make(map[string]string, len(items))
	for _, raw := range items {
		fields, err := modeloutput.Object(raw, "run_id", "summary")
		var id, content string
		if err != nil || json.Unmarshal(fields["run_id"], &id) != nil || json.Unmarshal(fields["summary"], &content) != nil {
			return nil, modeloutput.ErrInvalid
		}
		// 字符上限按原始字符串核对，入库前另检查去除空白后的字节数。
		if utf8.RuneCountInString(content) > 60 || strings.ContainsRune(content, 0) {
			return nil, modeloutput.ErrInvalid
		}
		content = strings.TrimSpace(content)
		if id == "" || byRun[id] != "" || content == "" || len(content) > s.EntryBytes {
			return nil, errors.New("概要存在重复轮次、空内容或正文超限")
		}
		byRun[id] = content
	}
	entries := make([]Entry, 0, len(turns))
	for _, turn := range turns {
		content, ok := byRun[turn.RunID]
		if !ok {
			return nil, errors.New("概要引用了未提交的轮次")
		}
		entries = append(entries, Entry{RunID: turn.RunID, UserSeq: turn.UserSeq, FinalSeq: turn.FinalSeq, Text: content})
	}
	return entries, nil
}
