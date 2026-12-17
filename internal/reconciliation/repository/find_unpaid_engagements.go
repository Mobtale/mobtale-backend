package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
)

const findUnpaidEngagementsSQL = `
	SELECT e.id, 'verified at ' || to_char(e.completed_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
	FROM engagements e
	WHERE e.status = 'verified' AND e.completed_at >= $1
	  AND NOT EXISTS (SELECT 1 FROM ledger_transactions t WHERE t.idempotency_key = $2 || e.id)
	ORDER BY e.completed_at
	LIMIT $3`

// FindUnpaidEngagements lists engagements verified since a time that have no
// ledger payment.
func FindUnpaidEngagements(ctx context.Context, q Querier, since time.Time, links models.LedgerLinks, limit int) ([]models.Issue, error) {
	return scanIssues(ctx, q, models.CheckUnpaidEngagement, findUnpaidEngagementsSQL, since, links.EngagementKeyPrefix, limit)
}
