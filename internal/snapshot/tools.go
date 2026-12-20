package snapshot

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"gonversatin/internal/conversation"
)

// 可选字段保留原始 JSON，区分省略、显式 null 和新值。
type arguments struct {
	ID            string          `json:"id"`
	ParentID      json.RawMessage `json:"parent_id"`
	Title         json.RawMessage `json:"title"`
	Content       json.RawMessage `json:"content"`
	Status        json.RawMessage `json:"status"`
	Time          json.RawMessage `json:"time"`
	MemoryIDs     []int64         `json:"memory_ids"`
	SourceNodeIDs []string        `json:"source_node_ids"`
}

type operation struct {
	name, description string
	fields, required  []string
}

var operations = []operation{
	{"create_node", "创建主题，返回新 ID。有正文、时间或状态时需指定来源。", []string{"parent_id", "title", "content", "status", "time", "memory_ids", "source_node_ids"}, []string{"title"}},
	{"update_node", "仅修改指定字段，null 清除可选值。parent_id 为 null 移到根层。仅关联记忆即可确认。", []string{"id", "parent_id", "title", "content", "status", "time", "memory_ids", "source_node_ids"}, []string{"id"}},
	{"remove_node", "仅移除叶节点，沉淀或合并时先转移有价值的信息。", []string{"id"}, []string{"id"}},
}

// Definitions 和运行时校验共用字段白名单，避免删除操作误接收修改参数。
func Definitions() []conversation.ToolDefinition {
	states := []any{nil}
	for _, s := range statuses {
		states = append(states, s)
	}
	props := map[string]any{
		"id":        map[string]string{"type": "string"},
		"parent_id": map[string]any{"type": []string{"string", "null"}},
		"title":     map[string]string{"type": "string"},
		"content":   map[string]any{"type": []string{"string", "null"}},
		"status":    map[string]any{"enum": states},
		"time": map[string]any{"type": []string{"object", "null"}, "required": []string{"start"}, "properties": map[string]any{
			"start": map[string]string{"type": "string"}, "end": map[string]string{"type": "string"}}, "additionalProperties": false},
		"memory_ids":      map[string]any{"type": "array", "items": map[string]string{"type": "integer"}},
		"source_node_ids": map[string]any{"type": "array", "items": map[string]string{"type": "string"}},
	}
	var defs []conversation.ToolDefinition
	for _, op := range operations {
		fields := map[string]any{}
		for _, k := range op.fields {
			fields[k] = props[k]
		}
		schema, _ := json.Marshal(map[string]any{"type": "object", "properties": fields, "required": op.required, "additionalProperties": false})
		defs = append(defs, conversation.ToolDefinition{Name: op.name, Description: op.description, Parameters: schema})
	}
	return defs
}

func decode(name string, raw json.RawMessage) (arguments, error) {
	var a arguments
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || json.Unmarshal(raw, &a) != nil {
		return a, errors.New("工具参数格式错误")
	}
	for _, op := range operations {
		if op.name != name {
			continue
		}
		for k := range fields {
			if !slices.Contains(op.fields, k) {
				return a, fmt.Errorf("不支持字段 %q", k)
			}
		}
		for _, k := range op.required {
			if len(fields[k]) == 0 {
				return a, fmt.Errorf("缺少字段 %s", k)
			}
		}
		return a, nil
	}
	return a, errors.New("未知快照工具")
}

func (a arguments) patch(n *Node) error {
	if len(a.Title) > 0 && (string(a.Title) == "null" || json.Unmarshal(a.Title, &n.Title) != nil) {
		return errors.New("标题须为字符串")
	}
	if len(a.Content) > 0 {
		n.Content = ""
		if json.Unmarshal(a.Content, &n.Content) != nil {
			return errors.New("正文须为字符串或 null")
		}
	}
	if len(a.Status) > 0 {
		n.Status = ""
		if json.Unmarshal(a.Status, &n.Status) != nil {
			return errors.New("状态须为字符串或 null")
		}
	}
	if len(a.Time) > 0 {
		// 时间作为完整字段替换，禁止复用旧对象，避免失败时污染原值。
		n.Time = nil
		dec := json.NewDecoder(bytes.NewReader(a.Time))
		dec.DisallowUnknownFields()
		if dec.Decode(&n.Time) != nil {
			return errors.New("时间须包含 start 和可选的 end，或为 null")
		}
	}
	return nil
}
