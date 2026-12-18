package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
)

const findRewardMismatchesSQL = `
	SELECT e.id, 'credited ' || COALESCE(SUM(le.amount), 0) || ' paise for ' || e.credits_earned || ' credits'
	FROM engagements e
	JOIN ledger_transactions t ON t.idempotency_key = $2 || e.id
	LEFT JOIN ledger_entries le ON le.transaction_id = t.id
	     AND le.account_id IN (SELECT a.id FROM ledger_accounts a WHERE a.type = $3)
	WHERE e.status = 'verified' AND e.completed_at >= $1
	GROUP BY e.id, e.credits_earned, e.completed_at
	HAVING COALESCE(SUM(le.amount), 0) <> e.credits_earned * $4
	ORDER BY e.completed_at
	LIMIT $5`

// FindRewardMismatches lists engagements verified since a time whose payment
// put a different amount in the wallet than the credits they earned.
func FindRewardMismatches(ctx context.Context, q Querier, since time.Time, links models.LedgerLinks, creditValuePaise int64, limit int) ([]models.Issue, error) {
	return scanIssues(ctx, q, models.CheckRewardMismatch, findRewardMismatchesSQL, since, links.EngagementKeyPrefix, links.WalletAccountType, creditValuePaise, limit)
}
