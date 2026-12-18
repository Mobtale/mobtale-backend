package services

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/credits/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// reversedCredits is what an already posted reversal took from the user's
// wallet, so a retried reversal answers as the first one did.
func (r *Reversals) reversedCredits(ctx context.Context, tx pgx.Tx, partnerUserID string, reversal []ledgermodels.Entry) (int64, error) {
	wallet, err := r.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountUserCredits, partnerUserID, false)
	if err != nil {
		return 0, err
	}
	return rules.CreditsOf(-rules.PaidTo(reversal, wallet.ID), r.settings.CreditValuePaise), nil
}
