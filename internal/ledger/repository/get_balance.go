package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

const getBalanceSQL = `SELECT balance FROM ledger_accounts WHERE id = $1`

func GetBalance(ctx context.Context, q Querier, accountID int64) (int64, error) {
	var balance int64
	err := q.QueryRow(ctx, getBalanceSQL, accountID).Scan(&balance)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, models.ErrAccountNotFound
	}
	return balance, err
}
