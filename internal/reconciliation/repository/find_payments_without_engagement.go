package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
)

const findPaymentsWithoutEngagementSQL = `
	SELECT t.id::text, 'key ' || t.idempotency_key
	FROM ledger_transactions t
	WHERE t.kind = ANY($2::text[]) AND t.created_at >= $1
	  AND NOT EXISTS (
	      SELECT 1 FROM engagements e
	      WHERE e.id = substr(t.idempotency_key, char_length($3) + 1) AND e.status = 'verified')
	ORDER BY t.id
	LIMIT $4`

// FindPaymentsWithoutEngagement lists engagement payments since a time whose
// engagement is missing or not verified.
func FindPaymentsWithoutEngagement(ctx context.Context, q Querier, since time.Time, links models.LedgerLinks, limit int) ([]models.Issue, error) {
	return scanIssues(ctx, q, models.CheckPaymentWithoutEngagement, findPaymentsWithoutEngagementSQL, since, links.EngagementKinds, links.EngagementKeyPrefix, limit)
}
