package services

import (
	"context"
	"errors"

	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// BalancePaise is everything in the user's wallet, reserved or not, without
// creating the wallet.
func (c *Credits) BalancePaise(ctx context.Context, partnerUserID string) (int64, error) {
	wallet, err := c.ledger.FindAccount(ctx, ledgermodels.AccountUserCredits, partnerUserID)
	if errors.Is(err, ledgermodels.ErrAccountNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return wallet.Balance, nil
}
