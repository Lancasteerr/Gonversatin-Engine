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
	CompactThreshold    int
	CompactTarget       int
	KeepRecentRuns      int
	SummaryOutputTokens int
}

func DefaultBudget() Budget {
	return Budget{
		ContextWindowTokens: 32768, OutputTokens: 2048, CompactThreshold: 24576,
		CompactTarget: 16384, KeepRecentRuns: 2, SummaryOutputTokens: 1024,
	}
}

func (b Budget) Validate() error {
	if b.ContextWindowTokens <= 0 || b.OutputTokens <= 0 || b.OutputTokens >= b.ContextWindowTokens ||
		b.SummaryOutputTokens <= 0 || b.SummaryOutputTokens >= b.ContextWindowTokens {
		return errors.New("模型窗口必须容纳主推理和摘要各自的输出预算")
	}
	if b.CompactTarget <= 0 || b.CompactTarget >= b.CompactThreshold ||
		b.CompactThreshold >= b.inputLimit() || b.KeepRecentRuns < 0 {
		return errors.New("需要满足 0 < 压缩目标 < 压缩阈值 < 输入上限，且保留轮数非负")
	}
	return nil
}

func (b Budget) inputLimit() int { return b.ContextWindowTokens - b.OutputTokens }

// 内容按 UTF-8 字节保守估算，并计入消息与函数定义的封装开销。
// 这是本地预算，最终 Token 数以 Qwen 对所选模型的计数为准。
func estimateRequest(request conversation.ModelRequest) int {
	return request.EstimatedTokens()
}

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
