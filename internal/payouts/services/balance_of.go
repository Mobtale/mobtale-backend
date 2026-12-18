package services

import (
	"context"
	"errors"

	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// balanceOf is an account's balance, zero when it was never opened.
func (s *Payouts) balanceOf(ctx context.Context, accountType, publisherID string) (int64, error) {
	account, err := s.ledger.FindAccount(ctx, accountType, publisherID)
	if errors.Is(err, ledgermodels.ErrAccountNotFound) {
		return 0, nil
	}
	return account.Balance, err
}
