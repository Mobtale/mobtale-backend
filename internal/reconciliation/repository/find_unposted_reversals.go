package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
)

const findUnpostedReversalsSQL = `
	SELECT e.id, 'reversed at ' || to_char(e.reversed_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
	FROM engagements e
	WHERE e.reversed_at >= $1
	  AND NOT EXISTS (SELECT 1 FROM ledger_transactions t WHERE t.idempotency_key = $2 || e.id)
	ORDER BY e.reversed_at
	LIMIT $3`

// FindUnpostedReversals lists engagements reversed since a time that have no
// ledger reversal.
func FindUnpostedReversals(ctx context.Context, q Querier, since time.Time, links models.LedgerLinks, limit int) ([]models.Issue, error) {
	return scanIssues(ctx, q, models.CheckUnpostedReversal, findUnpostedReversalsSQL, since, links.ReversalKeyPrefix, limit)
}
