package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"gonversatin/internal/runtime"
)

// 会话 ID 使用十进制字符串，避免浏览器丢失 bigint 的精度。省略才表示新建。
type chatRequest struct {
	ConversationID json.RawMessage `json:"conversation_id"`
	Text           string          `json:"text"`
}

type chatReply struct {
	ConversationID int64  `json:"conversation_id,string"`
	Reply          string `json:"reply"`
}

// 先确认请求和会话，再将推理交给服务生命周期。客户端断开不影响已开始的本轮。
func chatHandler(service context.Context, limits runtime.Limits,
	resolve func(context.Context, int64) (int64, error),
	run func(context.Context, int64, string) (string, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, prompt, ok := readPrompt(c.Writer, c.Request, limits)
		if !ok {
			return
		}
		lookup, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		id, err := resolve(lookup, id)
		cancel()
		if err != nil {
			operationError(c.Writer, err, 0)
			return
		}
		writeChat(c.Writer, service, id, prompt, run)
	}
}

// 两个聊天入口只在会话解析上有差异，推理都跟随服务生命周期。
func writeChat(w http.ResponseWriter, service context.Context, id int64, prompt string,
	run func(context.Context, int64, string) (string, error)) {
	reply, err := run(service, id, prompt)
	if err != nil {
		operationError(w, err, id)
		return
	}
	respond(w, http.StatusOK, chatReply{id, reply})
}

// JSON 转义会放大原文，因此分别限制请求体大小和解码后的输入字节数。
func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		fail(w, 415, "请使用 application/json", 0)
		return false
	}
	// MaxBytesReader 需要直接通知底层 HTTP 服务关闭超限连接，响应仍由 Gin 写出。
	limitWriter := w
	if wrapped, ok := w.(interface{ Unwrap() http.ResponseWriter }); ok {
		limitWriter = wrapped.Unwrap()
	}
	data, err := io.ReadAll(http.MaxBytesReader(limitWriter, r.Body, 32<<10))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		fail(w, 413, "请求体过大", 0)
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err != nil || !utf8.Valid(data) || dec.Decode(dst) != nil || dec.Decode(new(any)) != io.EOF {
		fail(w, 400, "需要有效的 JSON", 0)
		return false
	}
	return true
}

func readPrompt(w http.ResponseWriter, r *http.Request, limits runtime.Limits) (int64, string, bool) {
	var req chatRequest
	if !readJSON(w, r, &req) {
		return 0, "", false
	}
	if strings.TrimSpace(req.Text) == "" || strings.ContainsRune(req.Text, 0) {
		fail(w, 400, "需要有效的 JSON 和非空文本", 0)
		return 0, "", false
	}
	if limits.CheckPrompt(req.Text) != nil {
		fail(w, 413, "用户输入过大", 0)
		return 0, "", false
	}
	var id int64
	if req.ConversationID != nil {
		var value string
		if json.Unmarshal(req.ConversationID, &value) == nil {
			id, _ = positiveID(value)
		}
		if id == 0 {
			fail(w, 400, "会话 ID 必须是正整数字符串", 0)
			return 0, "", false
		}
	}
	return id, req.Text, true
}
