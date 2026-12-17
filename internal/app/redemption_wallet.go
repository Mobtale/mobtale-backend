package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	creditmodels "github.com/Mobtale/mobtale-backend/internal/credits/models"
	creditservices "github.com/Mobtale/mobtale-backend/internal/credits/services"
	redemptionmodels "github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

// RedemptionWallet lets redemption read and spend wallets through credits.
type RedemptionWallet struct {
	Credits *creditservices.Credits
}

func (w RedemptionWallet) BalancePaise(ctx context.Context, partnerUserID string) (int64, error) {
	return w.Credits.BalancePaise(ctx, partnerUserID)
}

func (w RedemptionWallet) Spend(ctx context.Context, tx pgx.Tx, s redemptionmodels.Spend) error {
	err := w.Credits.SpendRedemption(ctx, tx, creditmodels.RedemptionSpend{
		RedemptionID: s.RedemptionID, PartnerUserID: s.PartnerUserID, PublisherID: s.PublisherID,
		OrderRef: s.OrderRef, AmountPaise: s.AmountPaise,
	})
	if errors.Is(err, creditmodels.ErrInsufficientCredits) {
		return redemptionmodels.ErrInsufficientCredits
	}
	return err
}
