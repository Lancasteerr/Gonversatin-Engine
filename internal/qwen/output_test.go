package qwen

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gonversatin/internal/conversation"
)

// 从实际 HTTP 请求读取原始字段，避免与客户端复用结构体掩盖 JSON 标签拼写错误。
func TestStrictOutputRequest(t *testing.T) {
	for _, withTools := range []bool{false, true} {
		input := conversation.ModelRequest{OutputSchema: &conversation.OutputSchema{
			Name: "test_output", Schema: json.RawMessage(`{"type":"object","additionalProperties":false}`),
		}}
		if withTools {
			input.Tools = []conversation.ToolDefinition{{Name: "multiply", Parameters: json.RawMessage(`{"type":"object"}`)}}
		}
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
				return
			}
			if string(body["enable_thinking"]) != "false" || body["reasoning_effort"] != nil {
				t.Error("关闭思考时必须显式发送 false 并省略推理强度")
			}
			want := `{"type":"json_schema","json_schema":{"name":"test_output","strict":true,"schema":{"type":"object","additionalProperties":false}}}`
			if string(body["response_format"]) != want || (body["tools"] != nil) != withTools || (string(body["tool_choice"]) == `"auto"`) != withTools {
				t.Errorf("输出协议或工具不匹配: %s", body)
			}
			io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{}"}}]}`)
		}))
		defer server.Close()
		client, err := New(server.URL, "test", "test", Thinking{})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = client.Complete(t.Context(), input); err != nil {
			t.Fatal(err)
		}
	}
}

func TestInvalidOutputSchema(t *testing.T) {
	client := Client{model: "test"}
	if _, err := client.makeRequest(conversation.ModelRequest{}); err == nil {
		t.Fatal("缺少输出协议时不应发送请求")
	}
	for _, s := range []string{"", "null", "[]", `{"type":"string"}`, "{"} {
		if _, err := client.makeRequest(conversation.ModelRequest{OutputSchema: &conversation.OutputSchema{Name: "test", Schema: json.RawMessage(s)}}); err == nil {
			t.Errorf("错误地接受了 %q", s)
		}
	}
}

// 普通 400、服务繁忙或认证失败不能触发能力判断，也不应暴露服务端正文。
func TestSchemaErrorClassification(t *testing.T) {
	for _, tc := range []struct {
		status      int
		message     string
		unsupported bool
	}{
		{400, "response_format is not supported with tools", true},
		{422, "model does not support json_schema", true},
		{400, "invalid response_format", false}, {400, "unsupported model", false},
		{401, "unsupported json_schema", false}, {429, "unsupported json_schema", false},
	} {
		body := `{"error":{"message":"private ` + tc.message + `"}}`
		err := responseError(&http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(body))})
		if errors.Is(err, conversation.ErrSchemaUnsupported) != tc.unsupported || strings.Contains(err.Error(), "private") {
			t.Fatal(tc, err)
		}
	}
}
