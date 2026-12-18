package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
)

const findReversalsWithoutEngagementSQL = `
	SELECT t.id::text, 'key ' || t.idempotency_key
	FROM ledger_transactions t
	WHERE t.kind = $2 AND t.created_at >= $1 AND starts_with(t.idempotency_key, $3)
	  AND NOT EXISTS (
	      SELECT 1 FROM engagements e
	      WHERE e.id = substr(t.idempotency_key, char_length($3) + 1) AND e.reversed_at IS NOT NULL)
	ORDER BY t.id
	LIMIT $4`

// FindReversalsWithoutEngagement lists engagement reversals since a time
// whose engagement is missing or not marked reversed.
func FindReversalsWithoutEngagement(ctx context.Context, q Querier, since time.Time, links models.LedgerLinks, limit int) ([]models.Issue, error) {
	return scanIssues(ctx, q, models.CheckReversalWithoutEngagement, findReversalsWithoutEngagementSQL, since, links.ReversalKind, links.ReversalKeyPrefix, limit)
}
