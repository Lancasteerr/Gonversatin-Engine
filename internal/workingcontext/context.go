package workingcontext

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/shortterm"
	"gonversatin/internal/snapshot"
)

// Journal 的作用域是一轮会话执行，Append 返回提交后的消息序号。
type Journal interface {
	historyReader
	gapStore
	InterruptedRun(context.Context) ([]conversation.Message, error)
	Snapshot(context.Context) (snapshot.Tree, error)
	ActivePlans(context.Context, time.Time, int) ([]conversation.Plan, error)
	Append(context.Context, conversation.Message) (int64, error)
	Finish(context.Context, conversation.Message, int64, []string) (int64, error)
}

// Store 在回调期间提供会话的执行权和同一份 Journal。
type Store interface {
	WithRun(context.Context, int64, func(Journal) error) error
}

type Manager struct {
	Store            Store
	SystemPrompt     string
	Budget           Budget
	Fallback         shortterm.Fallback
	RuntimeLocation  *time.Location
	SnapshotLocation *time.Location
	Observe          func(Observation)
}

// WorkingContext 只在当前 Run 内使用。消息提交成功后才进入内存上下文。
type WorkingContext struct {
	manager       Manager
	journal       Journal
	runID         string
	recovery      []conversation.Message
	selected      *historySelection
	current       []conversation.Message
	currentTokens int
}

func (m Manager) WithRun(ctx context.Context, conversationID int64, run func(*WorkingContext) error) error {
	if err := m.Budget.Validate(); err != nil {
		return err
	}
	return m.Store.WithRun(ctx, conversationID, func(journal Journal) error {
		w := &WorkingContext{manager: m, journal: journal, runID: rand.Text()}
		interrupted, err := journal.InterruptedRun(ctx)
		if err != nil {
			return fmt.Errorf("加载中断工具记录: %w", err)
		}
		w.recovery, err = replayHistory(interrupted)
		if err != nil {
			return err
		}
		return run(w)
	})
}

func (w *WorkingContext) Append(ctx context.Context, message conversation.Message) (int64, error) {
	message.RunID = w.runID
	seq, err := w.journal.Append(ctx, message)
	if err != nil {
		return 0, fmt.Errorf("提交 %s 消息: %w", message.Kind, err)
	}
	w.record(message, seq)
	return seq, nil
}

// Finish 的首条事件是本轮已提交的用户输入。记忆仅写入存储，不进入原文窗口。
func (w *WorkingContext) Finish(ctx context.Context, reply string, memories []string) error {
	m := conversation.Message{RunID: w.runID, Kind: conversation.AssistantFinal, Text: reply}
	seq, err := w.journal.Finish(ctx, m, w.current[0].Seq, memories)
	if err != nil {
		return fmt.Errorf("提交最终回复: %w", err)
	}
	w.record(m, seq)
	return nil
}

func (w *WorkingContext) record(message conversation.Message, seq int64) {
	message.Seq = seq
	w.current = append(w.current, message)
	w.currentTokens += EstimateMessage(message)
}

// CurrentTokens 返回本轮已提交原始事件的估算开销。
func (w *WorkingContext) CurrentTokens() int { return w.currentTokens }
