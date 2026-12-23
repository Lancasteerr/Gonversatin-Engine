package qwen

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"gonversatin/internal/conversation"
)

const maxResponseBytes = 8 << 20

// Thinking 在客户端创建时确定，整轮请求及工具回执后的推理共用同一配置。
type Thinking struct {
	Enabled bool
	Effort  string
}

// Client 只实现 Qwen 的非流式 Chat Completions 协议。
type Client struct {
	endpoint string
	apiKey   string
	model    string
	thinking Thinking
	client   *http.Client
}

func New(baseURL, apiKey, model string, thinking Thinking) (*Client, error) {
	base, err := url.Parse(baseURL)
	if err != nil || base.Host == "" || (base.Scheme != "https" && base.Scheme != "http") ||
		base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return nil, errors.New("QWEN_BASE_URL 必须是有效的 Qwen API 基础地址")
	}
	if strings.TrimSpace(apiKey) == "" || strings.TrimSpace(model) == "" {
		return nil, errors.New("需要配置 DASHSCOPE_API_KEY 和 Qwen 模型")
	}
	base.Path = strings.TrimRight(base.Path, "/") + "/chat/completions"
	return &Client{
		endpoint: base.String(), apiKey: apiKey, model: model, thinking: thinking,
		// 避免把带鉴权的模型请求隐式转给其他地址。
		client: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

func (c *Client) Complete(ctx context.Context, input conversation.ModelRequest) (conversation.Message, error) {
	payload, err := c.makeRequest(input)
	if err != nil {
		return conversation.Message{}, err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return conversation.Message{}, fmt.Errorf("编码 Qwen 请求: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return conversation.Message{}, err
	}
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Content-Type", "application/json")
	response, err := c.client.Do(request)
	if err != nil {
		return conversation.Message{}, fmt.Errorf("请求 Qwen: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return conversation.Message{}, responseError(response)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes+1))
	if err != nil {
		return conversation.Message{}, fmt.Errorf("读取 Qwen 响应: %w", err)
	}
	if len(data) > maxResponseBytes {
		return conversation.Message{}, errors.New("Qwen 响应超过读取上限")
	}
	return decodeResponse(data)
}
