package workingcontext

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"gonversatin/internal/conversation"
)

// Journal 的作用域是一轮会话执行，Append 返回提交后的消息序号。
type Journal interface {
	Load(context.Context) (History, error)
	Append(context.Context, conversation.Message) (int64, error)
	SaveSummary(context.Context, SummaryState) error
}

// Store 在回调期间提供会话的执行权和同一份 Journal。
type Store interface {
	WithRun(context.Context, int64, func(Journal) error) error
}

type Manager struct {
	Store           Store
	SystemPrompt    string
	Budget          Budget
	Summarize       func(context.Context, conversation.ModelRequest) (conversation.Message, error)
	Recent          *RecentMemory
	RuntimeLocation *time.Location
	Observe         func(Observation)
}

// History 包含最新摘要和游标之后的原始消息。
type History struct {
	Summary  SummaryState
	Messages []conversation.Message
}

type SummaryState struct {
	Text              string
	CompactedUntilSeq int64
	Tokens            int
	Version           int64
}

// WorkingContext 只在当前 Run 内使用。消息提交成功后才进入内存上下文。
type WorkingContext struct {
	manager       Manager
	journal       Journal
	runID         string
	summary       SummaryState
	history       []conversation.Message
	current       []conversation.Message
	currentTokens int
	recent        *recentRun
}

func (m Manager) WithRun(ctx context.Context, conversationID int64, run func(*WorkingContext) error) error {
	if err := m.Budget.Validate(); err != nil {
		return err
	}
	return m.Store.WithRun(ctx, conversationID, func(journal Journal) error {
		w := &WorkingContext{manager: m, journal: journal, runID: rand.Text()}
		if m.Recent != nil {
			recent, err := m.openRecent(ctx, journal)
			if err != nil {
				return err
			}
			w.recent = recent
			return run(w)
		}
		loaded, err := journal.Load(ctx)
		if err != nil {
			return fmt.Errorf("加载会话历史: %w", err)
		}
		history, err := replayHistory(loaded.Messages)
		if err != nil {
			return fmt.Errorf("重建会话历史: %w", err)
		}
		w.summary, w.history = loaded.Summary, history
		return run(w)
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
	w.currentTokens += EstimateMessage(message)
	return seq, nil
}

// CurrentTokens 返回本轮已提交原始事件的估算开销。
func (w *WorkingContext) CurrentTokens() int { return w.currentTokens }

// Prepare 每次主推理都重新组装。旧摘要路径仅供显式回退使用。
func (w *WorkingContext) Prepare(ctx context.Context, tools []conversation.ToolDefinition) (conversation.ModelRequest, error) {
	if err := ctx.Err(); err != nil {
		return conversation.ModelRequest{}, err
	}
	if w.recent != nil {
		return w.prepareRecent(ctx, tools)
	}
	return w.prepareLegacy(ctx, tools)
}
