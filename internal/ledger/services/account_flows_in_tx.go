package services

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

// AccountFlowsInTx sums what came into an account before a time and all that
// ever left it, inside a transaction the caller owns.
func (l *Ledger) AccountFlowsInTx(ctx context.Context, tx pgx.Tx, accountID int64, before time.Time) (models.AccountFlows, error) {
	return repository.SumAccountFlows(ctx, tx, accountID, before)
}
