package repository

import (
	"context"
	"time"
)

const sumDebitsSinceSQL = `
	SELECT COALESCE(-SUM(e.amount), 0)
	FROM ledger_entries e
	JOIN ledger_transactions t ON t.id = e.transaction_id
	WHERE e.account_id = $1
	  AND e.amount < 0
	  AND e.created_at >= $2
	  AND NOT (t.kind = ANY($3::text[]))`

// SumDebitsSince returns how much left the account since the given time, as
// a positive number, leaving out transactions of the given kinds.
func SumDebitsSince(ctx context.Context, q Querier, accountID int64, since time.Time, exceptKinds []string) (int64, error) {
	if exceptKinds == nil {
		exceptKinds = []string{}
	}
	var total int64
	err := q.QueryRow(ctx, sumDebitsSinceSQL, accountID, since, exceptKinds).Scan(&total)
	return total, err
}
