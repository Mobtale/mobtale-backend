package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
)

const findUnspentRedemptionsSQL = `
	SELECT r.id, 'confirmed at ' || to_char(r.decided_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
	FROM redemptions r
	WHERE r.status = 'confirmed' AND r.decided_at >= $1
	  AND NOT EXISTS (SELECT 1 FROM ledger_transactions t WHERE t.idempotency_key = $2 || r.id)
	ORDER BY r.decided_at
	LIMIT $3`

// FindUnspentRedemptions lists redemptions confirmed since a time that the
// ledger never spent.
func FindUnspentRedemptions(ctx context.Context, q Querier, since time.Time, links models.LedgerLinks, limit int) ([]models.Issue, error) {
	return scanIssues(ctx, q, models.CheckUnspentRedemption, findUnspentRedemptionsSQL, since, links.RedemptionKeyPrefix, limit)
}
