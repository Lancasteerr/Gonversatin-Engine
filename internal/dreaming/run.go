package dreaming

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gonversatin/internal/conversation"
	"gonversatin/internal/modeloutput"
	"gonversatin/internal/snapshot"
)

// 完成信号只允许确认本批已处理；具体修改必须经过快照工具。
var dreamSchema = modeloutput.MustDefine("dream_final", `{
	"type": "object",
	"properties": {"Completed": {"type": "boolean", "const": true}},
	"required": ["Completed"],
	"additionalProperties": false
}`)

type SnapshotStore interface {
	DreamBatch(context.Context, int) (int64, snapshot.Tree, []snapshot.Memory, error)
	PublishSnapshot(context.Context, int64, int64, snapshot.Tree) (bool, error)
}

// DreamRun 复用模型协议，独立维护工作副本和工具回执，绝不写入聊天历史。
type DreamRun struct {
	Store                     SnapshotStore
	Complete                  func(context.Context, conversation.ModelRequest) (conversation.Message, error)
	BatchSize, MaxSteps       int
	InputTokens, OutputTokens int
	Location                  *time.Location
}

func (job DreamRun) Run(ctx context.Context) (bool, error) {
	if job.BatchSize <= 0 || job.MaxSteps <= 0 || job.InputTokens <= 0 || job.OutputTokens <= 0 {
		return false, errors.New("DreamRun 批次、步数与预算必须为正数")
	}
	cursor, tree, batch, err := job.Store.DreamBatch(ctx, job.BatchSize)
	if err != nil || len(batch) == 0 {
		return false, err
	}
	now := time.Now().UTC()
	if job.Location != nil {
		now = now.In(job.Location)
	}
	req, count, err := job.prepare(now, tree, batch)
	if err != nil {
		return false, err
	}
	editor := snapshot.NewEditor(tree, batch[:count])
	// 后续推理总能看见当前树，只保留最近一批完整调用和回执，避免变更记录挤占快照空间。
	var changes snapshot.Tree
	for step := 0; step < job.MaxSteps; step++ {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		if req.EstimatedTokens() > job.InputTokens {
			return false, errors.New("DreamRun 输入超出预算")
		}
		answer, err := job.Complete(ctx, req)
		if err != nil {
			return false, fmt.Errorf("记忆整理第 %d 步: %w", step+1, err)
		}
		switch answer.Kind {
		case conversation.AssistantFinal:
			fields, err := modeloutput.Object([]byte(answer.Text), "Completed")
			if err != nil || string(fields["Completed"]) != "true" {
				return false, fmt.Errorf("记忆整理未明确结束: %w", modeloutput.ErrInvalid)
			}
			if err := ctx.Err(); err != nil {
				return false, err
			}
			size, err := snapshotSize(editor.Nodes)
			if err != nil {
				return false, err
			}
			if size > job.InputTokens/3 {
				return false, errors.New("用户快照超出容量上限")
			}
			return job.Store.PublishSnapshot(ctx, cursor, batch[count-1].ID, changes)
		case conversation.AssistantToolCalls:
			replies, err := editBatch(editor, answer.ToolCalls)
			if err != nil {
				return false, err
			}
			changes = editor.Nodes
			req.Messages = append(req.Messages[:3:3], answer)
			req.Messages = append(req.Messages, replies...)
			if err := job.render(&req, now, changes); err != nil {
				return false, err
			}
		default:
			return false, errors.New("不支持的 DreamRun 响应")
		}
	}
	return false, errors.New("记忆整理达到推理步数上限")
}

// 任何非法操作都会终止当前批次，避免模型在修改不完整时推进游标。
func editBatch(editor *snapshot.Editor, calls []conversation.ToolCall) ([]conversation.Message, error) {
	if len(calls) == 0 {
		return nil, errors.New("快照工具批次为空")
	}
	seen := make(map[string]bool, len(calls))
	replies := make([]conversation.Message, 0, len(calls))
	for _, call := range calls {
		if call.ID == "" || seen[call.ID] {
			return nil, errors.New("快照工具调用 ID 为空或重复")
		}
		seen[call.ID] = true
		id, err := editor.Apply(call.Name, json.RawMessage(call.Arguments))
		if err != nil {
			return nil, fmt.Errorf("编辑快照 %s: %w", call.Name, err)
		}
		replies = append(replies, conversation.Message{Kind: conversation.ToolReceipt, Receipt: &conversation.Receipt{
			CallID: call.ID, Source: conversation.FromTool, Status: conversation.Succeeded, Content: "节点 " + id,
		}})
	}
	return replies, nil
}

// 存储容量不随静默时间的位数变化，给工具、提示词和新记忆保留其余空间。
func snapshotSize(tree snapshot.Tree) (int, error) {
	body, err := json.Marshal(tree)
	return len(body), err
}
