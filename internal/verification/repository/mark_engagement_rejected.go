package repository

import (
	"context"
	"time"
)

const markEngagementRejectedSQL = `
	UPDATE engagements
	SET status = 'rejected', completed_at = $2, completion_key = $3, answer_option_id = $4, rejection_reason = $5
	WHERE id = $1 AND status = 'started'`

func MarkEngagementRejected(ctx context.Context, q Querier, id string, at time.Time, key, answerOptionID, reason string) error {
	_, err := q.Exec(ctx, markEngagementRejectedSQL, id, at, key, answerOptionID, reason)
	return err
}
