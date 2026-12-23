package qwen

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"gonversatin/internal/conversation"
)

// 结构化输出只约束最终正文，工具参数仍由各自的 function 定义描述。
type responseFormat struct {
	Type       string `json:"type"`
	JSONSchema struct {
		Name   string          `json:"name"`
		Strict bool            `json:"strict"`
		Schema json.RawMessage `json:"schema"`
	} `json:"json_schema"`
}

func makeFormat(output *conversation.OutputSchema) (*responseFormat, error) {
	var root struct {
		Type string `json:"type"`
	}
	if output == nil || strings.TrimSpace(output.Name) == "" ||
		json.Unmarshal(output.Schema, &root) != nil || root.Type != "object" {
		return nil, errors.New("需要具名的对象输出 Schema")
	}
	format := &responseFormat{Type: "json_schema"}
	format.JSONSchema.Name = output.Name
	format.JSONSchema.Strict = true
	format.JSONSchema.Schema = output.Schema
	return format, nil
}

// 服务端的错误消息可能回显请求，只在本地识别明确的能力冲突，不透传错误体。
func responseError(response *http.Response) error {
	status := response.StatusCode
	if status == http.StatusBadRequest || status == http.StatusUnprocessableEntity {
		var body struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
				Param   string `json:"param"`
			} `json:"error"`
		}
		if json.NewDecoder(io.LimitReader(response.Body, 16<<10)).Decode(&body) == nil {
			e := body.Error
			s := strings.ToLower(e.Param + " " + e.Message)
			format := strings.Contains(s, "response_format") || strings.Contains(s, "json_schema") || strings.Contains(s, "json schema")
			rejected := e.Code == "unsupported_parameter" || e.Code == "unsupported_value" ||
				strings.Contains(s, "not support") || strings.Contains(s, "unsupported") ||
				strings.Contains(s, "cannot be used") || strings.Contains(s, "不支持")
			if format && rejected {
				return fmt.Errorf("Qwen 返回 HTTP %d: %w", status, conversation.ErrSchemaUnsupported)
			}
		}
	}
	return fmt.Errorf("Qwen 返回 HTTP %d", status)
}
