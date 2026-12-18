package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

// EnsureAccountInTx is EnsureAccount inside a transaction the caller owns, so
// a caller that already holds locks does not wait on a second connection.
func (l *Ledger) EnsureAccountInTx(ctx context.Context, tx pgx.Tx, accountType, ownerRef string, allowNegative bool) (models.Account, error) {
	account, err := repository.UpsertAccount(ctx, tx, accountType, ownerRef, models.DefaultCurrency, allowNegative)
	if err != nil {
		return models.Account{}, fmt.Errorf("ensure account: %w", err)
	}
	return account, nil
}
