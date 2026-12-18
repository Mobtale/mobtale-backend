package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

const sumAccountFlowsSQL = `
	SELECT COALESCE(SUM(amount) FILTER (WHERE amount > 0 AND created_at < $2), 0),
	       COALESCE(-SUM(amount) FILTER (WHERE amount < 0), 0)
	FROM ledger_entries WHERE account_id = $1`

// SumAccountFlows sums what came into an account before a time and all that
// ever left it.
func SumAccountFlows(ctx context.Context, q Querier, accountID int64, before time.Time) (models.AccountFlows, error) {
	var f models.AccountFlows
	err := q.QueryRow(ctx, sumAccountFlowsSQL, accountID, before).Scan(&f.CreditedBefore, &f.DebitedTotal)
	return f, err
}
