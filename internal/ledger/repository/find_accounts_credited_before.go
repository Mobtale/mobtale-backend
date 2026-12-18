package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

const findAccountsCreditedBeforeSQL = `
	SELECT a.id, a.type, a.owner_ref, a.currency, a.balance, a.allow_negative
	FROM ledger_accounts a
	WHERE a.type = $1 AND a.currency = $2 AND a.balance > 0 AND a.id > $3
	  AND EXISTS (
	      SELECT 1 FROM ledger_entries e
	      WHERE e.account_id = a.id AND e.amount > 0 AND e.created_at < $4)
	ORDER BY a.id
	LIMIT $5`

// FindAccountsCreditedBefore pages, by id after afterID, through accounts of
// one type that hold money and were credited before the given time.
func FindAccountsCreditedBefore(ctx context.Context, q Querier, accountType, currency string, before time.Time, afterID int64, limit int) ([]models.Account, error) {
	rows, err := q.Query(ctx, findAccountsCreditedBeforeSQL, accountType, currency, afterID, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var accounts []models.Account
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(&a.ID, &a.Type, &a.OwnerRef, &a.Currency, &a.Balance, &a.AllowNegative); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}
