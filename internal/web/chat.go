package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"gonversatin/internal/postgres"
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
	run func(context.Context, int64, string) (string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, prompt, ok := readPrompt(w, r, limits)
		if !ok {
			return
		}
		lookup, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		id, err := resolve(lookup, id)
		cancel()
		if err != nil {
			operationError(w, err, 0)
			return
		}
		reply, err := run(service, id, prompt)
		if err != nil {
			operationError(w, err, id)
			return
		}
		respond(w, http.StatusOK, chatReply{id, reply})
	}
}

// JSON 转义会放大原文，因此分别限制请求体大小和解码后的输入字节数。
func readPrompt(w http.ResponseWriter, r *http.Request, limits runtime.Limits) (int64, string, bool) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		fail(w, 415, "请使用 application/json", 0)
		return 0, "", false
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 32<<10))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		fail(w, 413, "请求体过大", 0)
		return 0, "", false
	}
	var req chatRequest
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err != nil || !utf8.Valid(data) || dec.Decode(&req) != nil || dec.Decode(new(any)) != io.EOF || strings.TrimSpace(req.Text) == "" || strings.ContainsRune(req.Text, 0) {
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

// 采用唯一的十进制表示，拒绝符号、前导零和溢出。
func positiveID(value string) (int64, bool) {
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || n <= 0 || strconv.FormatInt(n, 10) != value {
		return 0, false
	}
	return n, true
}

// 调用失败时可能已提交部分消息，客户端可按已解析出的会话 ID 查询历史。
func operationError(w http.ResponseWriter, err error, id int64) {
	switch {
	case errors.Is(err, postgres.ErrConversationBusy):
		fail(w, 409, "会话正在执行", id)
	case errors.Is(err, postgres.ErrConversationMissing):
		fail(w, 404, "会话不存在", id)
	case errors.Is(err, context.DeadlineExceeded):
		fail(w, 504, "处理超时", id)
	case errors.Is(err, context.Canceled):
		fail(w, 503, "处理已中断", id)
	default:
		fail(w, 500, "处理请求失败", id)
	}
}
