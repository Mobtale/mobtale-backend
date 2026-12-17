package services

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

// BalanceInTx reads a balance inside a transaction the caller owns.
func (l *Ledger) BalanceInTx(ctx context.Context, tx pgx.Tx, accountID int64) (int64, error) {
	return repository.GetBalance(ctx, tx, accountID)
}
