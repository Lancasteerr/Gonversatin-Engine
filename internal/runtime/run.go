package runtime

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/workingcontext"
)

type Model interface {
	Complete(context.Context, conversation.ModelRequest) (conversation.Message, error)
}

type Tools interface {
	Definitions() []conversation.ToolDefinition
	Execute(context.Context, conversation.ToolCall) conversation.ToolResult
}

var ErrStepLimit = errors.New("已达到本轮模型调用次数上限")

// Runtime 控制一轮推理与工具调用；消息状态由 WorkingContext 管理。
type Runtime struct {
	Model       Model
	Tools       Tools
	Context     workingcontext.Manager
	RunTimeout  time.Duration
	ToolTimeout time.Duration
	MaxSteps    int
	Limits      Limits
	// 只上报降级事件，不传递可能包含用户信息的原始输出。
	CaptureFailed func()
}

func (r Runtime) Run(ctx context.Context, conversationID int64, prompt string) (string, error) {
	if conversationID <= 0 || strings.TrimSpace(prompt) == "" {
		return "", errors.New("需要有效的会话 ID 和提示词")
	}
	if r.RunTimeout <= 0 || r.ToolTimeout <= 0 || r.MaxSteps <= 0 {
		return "", errors.New("Runtime 的超时和模型调用上限必须为正数")
	}
	if err := r.Limits.CheckPrompt(prompt); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, r.RunTimeout)
	defer cancel()

	r.Context.SystemPrompt += "\n" + finalPrompt
	var reply string
	err := r.Context.WithRun(ctx, conversationID, func(w *workingcontext.WorkingContext) error {
		var err error
		reply, err = r.run(ctx, w, prompt)
		return err
	})
	return reply, err
}

func (r Runtime) run(ctx context.Context, w *workingcontext.WorkingContext, prompt string) (string, error) {
	if _, err := w.Append(ctx, conversation.Message{Kind: conversation.User, Text: prompt}); err != nil {
		return "", err
	}
	tools := r.Tools.Definitions()
	for step := 1; step <= r.MaxSteps; step++ {
		request, err := w.Prepare(ctx, tools)
		if err != nil {
			return "", err
		}
		answer, err := r.Model.Complete(ctx, request)
		if err != nil {
			return "", fmt.Errorf("第 %d 次模型调用: %w", step, err)
		}
		switch answer.Kind {
		case conversation.AssistantFinal:
			final, err := parseFinal(answer.Text)
			if err != nil {
				return "", err
			}
			if final.CaptureFailed && r.CaptureFailed != nil {
				r.CaptureFailed()
			}
			answer.Text = final.Reply
			if !r.Limits.fitsRun(w.CurrentTokens() + workingcontext.EstimateMessage(answer)) {
				return "", ErrRunTooLarge
			}
			if err := w.Finish(ctx, final.Reply, final.Memories); err != nil {
				return "", err
			}
			return answer.Text, nil
		case conversation.AssistantToolCalls:
			if err := r.runTools(ctx, w, answer, step < r.MaxSteps); err != nil {
				return "", err
			}
		default:
			return "", fmt.Errorf("模型返回不支持的消息类型 %q", answer.Kind)
		}
	}
	return "", ErrStepLimit
}
