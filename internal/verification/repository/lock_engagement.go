package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

const lockEngagementSQL = `SELECT ` + engagementColumns + ` FROM engagements WHERE id = $1 FOR UPDATE`

// LockEngagement reads an engagement and holds it until the transaction
// ends, so two completions of one engagement run one after the other.
func LockEngagement(ctx context.Context, q Querier, id string) (models.Engagement, error) {
	return scanEngagement(q.QueryRow(ctx, lockEngagementSQL, id))
}
