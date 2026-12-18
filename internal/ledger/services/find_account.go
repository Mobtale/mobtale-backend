package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

// FindAccount reads an account without creating it, in the default currency.
// A missing account is ErrAccountNotFound, so readers need not create
// accounts just to show a zero balance.
func (l *Ledger) FindAccount(ctx context.Context, accountType, ownerRef string) (models.Account, error) {
	return repository.FindAccount(ctx, l.pool, accountType, ownerRef, models.DefaultCurrency)
}
