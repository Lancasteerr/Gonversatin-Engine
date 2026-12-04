package workingcontext

import (
	"context"
	"slices"

	"gonversatin/internal/conversation"
)

// MemoryStore 为单次 CLI 执行提供轮内存储，用于先验证模型和工具闭环。
type MemoryStore struct{}

func (MemoryStore) WithRun(ctx context.Context, _ int64, run func(Journal) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return run(&memoryJournal{})
}

type memoryJournal struct {
	messages []conversation.Message
}

func (j *memoryJournal) Load(ctx context.Context) ([]conversation.Message, error) {
	return slices.Clone(j.messages), ctx.Err()
}

func (j *memoryJournal) Append(ctx context.Context, message conversation.Message) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	message.Seq = int64(len(j.messages)) + 1
	j.messages = append(j.messages, message)
	return message.Seq, nil
}
