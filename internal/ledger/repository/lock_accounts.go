package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

const lockAccountsSQL = `
	SELECT id, currency, balance, allow_negative
	FROM ledger_accounts
	WHERE id = ANY($1)
	ORDER BY id
	FOR UPDATE`

func LockAccounts(ctx context.Context, tx pgx.Tx, sortedIDs []int64) (map[int64]models.LockedAccount, error) {
	rows, err := tx.Query(ctx, lockAccountsSQL, sortedIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	locked := make(map[int64]models.LockedAccount, len(sortedIDs))
	for rows.Next() {
		var id int64
		var a models.LockedAccount
		if err := rows.Scan(&id, &a.Currency, &a.Balance, &a.AllowNegative); err != nil {
			return nil, err
		}
		locked[id] = a
	}
	return locked, rows.Err()
}
