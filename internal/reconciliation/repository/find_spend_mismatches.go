package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
)

const findSpendMismatchesSQL = `
	SELECT r.id, 'debited ' || -COALESCE(SUM(le.amount), 0) || ' paise for ' || r.amount_paise
	FROM redemptions r
	JOIN ledger_transactions t ON t.idempotency_key = $2 || r.id
	LEFT JOIN ledger_entries le ON le.transaction_id = t.id
	     AND le.account_id IN (SELECT a.id FROM ledger_accounts a WHERE a.type = $3)
	WHERE r.status = 'confirmed' AND r.decided_at >= $1
	GROUP BY r.id, r.amount_paise, r.decided_at
	HAVING -COALESCE(SUM(le.amount), 0) <> r.amount_paise
	ORDER BY r.decided_at
	LIMIT $4`

// FindSpendMismatches lists redemptions confirmed since a time whose spend
// took a different amount from the wallet than the redemption holds.
func FindSpendMismatches(ctx context.Context, q Querier, since time.Time, links models.LedgerLinks, limit int) ([]models.Issue, error) {
	return scanIssues(ctx, q, models.CheckSpendMismatch, findSpendMismatchesSQL, since, links.RedemptionKeyPrefix, links.WalletAccountType, limit)
}
