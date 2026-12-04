package workingcontext

import (
	"context"
	"crypto/rand"
	"fmt"
	"slices"

	"gonversatin/internal/conversation"
)

// Journal 的作用域是一轮会话执行，Append 返回提交后的消息序号。
type Journal interface {
	Load(context.Context) ([]conversation.Message, error)
	Append(context.Context, conversation.Message) (int64, error)
}

// Store 在回调期间提供会话的执行权和同一份 Journal。
type Store interface {
	WithRun(context.Context, int64, func(Journal) error) error
}

type Manager struct {
	Store           Store
	SystemPrompt    string
	MaxOutputTokens int
}

// WorkingContext 只在当前 Run 内使用。消息提交成功后才进入内存上下文。
type WorkingContext struct {
	journal         Journal
	runID           string
	systemPrompt    string
	maxOutputTokens int
	history         []conversation.Message
	current         []conversation.Message
}

func (m Manager) WithRun(ctx context.Context, conversationID int64, run func(*WorkingContext) error) error {
	return m.Store.WithRun(ctx, conversationID, func(journal Journal) error {
		history, err := journal.Load(ctx)
		if err != nil {
			return fmt.Errorf("加载会话历史: %w", err)
		}
		history, err = replayHistory(history)
		if err != nil {
			return fmt.Errorf("重建会话历史: %w", err)
		}
		return run(&WorkingContext{
			journal: journal, runID: rand.Text(), systemPrompt: m.SystemPrompt,
			maxOutputTokens: m.MaxOutputTokens, history: history,
		})
	})
}

func (w *WorkingContext) Append(ctx context.Context, message conversation.Message) (int64, error) {
	message.RunID = w.runID
	seq, err := w.journal.Append(ctx, message)
	if err != nil {
		return 0, fmt.Errorf("提交 %s 消息: %w", message.Kind, err)
	}
	message.Seq = seq
	w.current = append(w.current, message)
	return seq, nil
}

// Prepare 返回一份独立的消息切片，供本次推理使用。
func (w *WorkingContext) Prepare(ctx context.Context, tools []conversation.ToolDefinition) (conversation.ModelRequest, error) {
	if err := ctx.Err(); err != nil {
		return conversation.ModelRequest{}, err
	}
	messages := []conversation.Message{{Kind: conversation.System, Text: w.systemPrompt}}
	messages = slices.Concat(messages, w.history, w.current)
	return conversation.ModelRequest{Messages: messages, Tools: tools, MaxOutputTokens: w.maxOutputTokens}, nil
}
