package workingcontext

import (
	"errors"

	"gonversatin/internal/conversation"
)

var ErrBudgetExceeded = errors.New("模型输入超过 Token 预算")

// Budget 对主推理与摘要请求分别预留输出空间。
type Budget struct {
	ContextWindowTokens int
	OutputTokens        int
	SummaryOutputTokens int
}

func DefaultBudget() Budget {
	return Budget{
		ContextWindowTokens: 32768, OutputTokens: 2048, SummaryOutputTokens: 1024,
	}
}

func (b Budget) Validate() error {
	if b.ContextWindowTokens <= 0 || b.OutputTokens <= 0 || b.OutputTokens >= b.ContextWindowTokens ||
		b.SummaryOutputTokens <= 0 || b.SummaryOutputTokens >= b.ContextWindowTokens {
		return errors.New("模型窗口必须容纳主推理和摘要各自的输出预算")
	}
	return nil
}

func (b Budget) inputLimit() int { return b.ContextWindowTokens - b.OutputTokens }

// EstimateMessage 与主请求使用同一套估算，供 Runtime 在追加事件前检查单轮预算。
func EstimateMessage(message conversation.Message) int {
	return message.EstimatedTokens()
}

// historyLimits 按模型总窗口计算。原文未用完的部分全部留给概要。
func (b Budget) historyLimits(available int) (total, raw int) {
	w := b.ContextWindowTokens
	total = min(w/2, max(0, available))
	// 先拆分再乘，避免大窗口整数溢出。
	return total, min(total, w/10*3+w%10*3/10)
}
