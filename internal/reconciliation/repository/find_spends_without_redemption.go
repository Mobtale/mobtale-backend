package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
)

const findSpendsWithoutRedemptionSQL = `
	SELECT t.id::text, 'key ' || t.idempotency_key
	FROM ledger_transactions t
	WHERE t.kind = $2 AND t.created_at >= $1
	  AND NOT EXISTS (
	      SELECT 1 FROM redemptions r
	      WHERE r.id = substr(t.idempotency_key, char_length($3) + 1) AND r.status = 'confirmed')
	ORDER BY t.id
	LIMIT $4`

// FindSpendsWithoutRedemption lists redemption spends since a time whose
// redemption is missing or not confirmed.
func FindSpendsWithoutRedemption(ctx context.Context, q Querier, since time.Time, links models.LedgerLinks, limit int) ([]models.Issue, error) {
	return scanIssues(ctx, q, models.CheckSpendWithoutRedemption, findSpendsWithoutRedemptionSQL, since, links.RedemptionKind, links.RedemptionKeyPrefix, limit)
}
