package repository

import (
	"context"
	"time"
)

const markEngagementVerifiedSQL = `
	UPDATE engagements
	SET status = 'verified', completed_at = $2, completion_key = $3, answer_option_id = $4,
	    credits_earned = $5, balance_credits_after = $6
	WHERE id = $1 AND status = 'started'`

func MarkEngagementVerified(ctx context.Context, q Querier, id string, at time.Time, key, answerOptionID string, creditsEarned, balanceCredits int64) error {
	_, err := q.Exec(ctx, markEngagementVerifiedSQL, id, at, key, answerOptionID, creditsEarned, balanceCredits)
	return err
}
