package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

func (l *Ledger) Balance(ctx context.Context, accountID int64) (int64, error) {
	return repository.GetBalance(ctx, l.pool, accountID)
}
