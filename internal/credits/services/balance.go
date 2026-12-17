package services

import (
	"context"
	"errors"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	"github.com/Mobtale/mobtale-backend/internal/credits/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// Balance reads a user's wallet without creating it: a user who has never
// earned has a zero balance.
func (c *Credits) Balance(ctx context.Context, partnerUserID string, now time.Time) (models.Balance, error) {
	var balancePaise int64
	wallet, err := c.ledger.FindAccount(ctx, ledgermodels.AccountUserCredits, partnerUserID)
	switch {
	case errors.Is(err, ledgermodels.ErrAccountNotFound):
	case err != nil:
		return models.Balance{}, err
	default:
		balancePaise = wallet.Balance
	}
	reserved, err := c.reservedPaise(ctx, partnerUserID)
	if err != nil {
		return models.Balance{}, err
	}
	value := c.settings.CreditValuePaise
	return models.Balance{
		BalanceCredits:   rules.CreditsOf(balancePaise, value),
		ReservedCredits:  rules.CreditsOf(reserved, value),
		AvailableCredits: rules.CreditsOf(balancePaise-reserved, value),
		AsOf:             now,
	}, nil
}
