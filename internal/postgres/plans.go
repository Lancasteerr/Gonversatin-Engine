package postgres

import (
	"context"
	"time"

	"gonversatin/internal/conversation"
)

// ActivePlans 只读取当前有效的计划，边界时刻视为已经到期。
func (j *journal) ActivePlans(ctx context.Context, now time.Time, limit int) ([]conversation.Plan, error) {
	rows, err := j.conn.Query(ctx, `
		SELECT plan_key, description, expires_at FROM conversation_plans
		WHERE conversation_id = $1 AND status = 'active' AND expires_at > $2
		ORDER BY expires_at, plan_key LIMIT $3`, j.conversationID, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var plans []conversation.Plan
	for rows.Next() {
		var plan conversation.Plan
		if err := rows.Scan(&plan.Key, &plan.Text, &plan.ExpiresAt); err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	return plans, rows.Err()
}

// SavePlan 是业务更新计划的入口，聊天上下文只读取有效计划。
func (s *Store) SavePlan(ctx context.Context, id int64, plan conversation.Plan, status string) error {
	conn, err := s.connect(ctx)
	if err != nil {
		return err
	}
	defer closeConnection(ctx, conn)
	_, err = conn.Exec(ctx, `
		INSERT INTO conversation_plans (conversation_id, plan_key, description, status, expires_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (conversation_id, plan_key) DO UPDATE
		SET description = EXCLUDED.description, status = EXCLUDED.status, expires_at = EXCLUDED.expires_at`,
		id, plan.Key, plan.Text, status, plan.ExpiresAt)
	return err
}
