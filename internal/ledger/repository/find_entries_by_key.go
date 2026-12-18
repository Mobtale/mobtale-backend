package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

const findEntriesByKeySQL = `
	SELECT le.account_id, le.amount
	FROM ledger_entries le
	JOIN ledger_transactions t ON t.id = le.transaction_id
	WHERE t.idempotency_key = $1
	ORDER BY le.id`

// FindEntriesByKey reads the entries of the transaction with that idempotency
// key, in the order they were written. No transaction is no entries.
func FindEntriesByKey(ctx context.Context, q Querier, key string) ([]models.Entry, error) {
	rows, err := q.Query(ctx, findEntriesByKeySQL, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []models.Entry
	for rows.Next() {
		var e models.Entry
		if err := rows.Scan(&e.AccountID, &e.Amount); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}
