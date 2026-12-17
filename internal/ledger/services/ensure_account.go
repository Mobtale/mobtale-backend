package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

// allowNegative only applies when the account is first created.
func (l *Ledger) EnsureAccount(ctx context.Context, accountType, ownerRef, currency string, allowNegative bool) (models.Account, error) {
	if currency == "" {
		currency = models.DefaultCurrency
	}
	account, err := repository.UpsertAccount(ctx, l.pool, accountType, ownerRef, currency, allowNegative)
	if err != nil {
		return models.Account{}, fmt.Errorf("ensure account: %w", err)
	}
	return account, nil
}
