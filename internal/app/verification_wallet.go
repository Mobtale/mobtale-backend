package app

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	creditmodels "github.com/Mobtale/mobtale-backend/internal/credits/models"
	creditservices "github.com/Mobtale/mobtale-backend/internal/credits/services"
	verificationmodels "github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// VerificationWallet lets verification pay engagements through credits and
// take payments back through credit reversals.
type VerificationWallet struct {
	Credits   *creditservices.Credits
	Reversals *creditservices.Reversals
}

func (v VerificationWallet) Pay(ctx context.Context, tx pgx.Tx, p verificationmodels.Payment) (verificationmodels.Paid, error) {
	issued, err := v.Credits.IssueForEngagement(ctx, tx, creditmodels.EngagementPayment{
		EngagementID: p.EngagementID, CampaignID: p.CampaignID, BrandName: p.BrandName, BudgetAccountID: p.BudgetAccountID,
		PartnerUserID: p.PartnerUserID, PublisherID: p.PublisherID, Environment: p.Environment,
		PricePaise: p.PricePaise, RewardCredits: p.RewardCredits,
	})
	if errors.Is(err, creditmodels.ErrBudgetExhausted) {
		return verificationmodels.Paid{}, verificationmodels.ErrBudgetExhausted
	}
	if err != nil {
		return verificationmodels.Paid{}, err
	}
	return verificationmodels.Paid{CreditsEarned: issued.CreditsEarned, AvailableCredits: issued.AvailableCredits}, nil
}

func (v VerificationWallet) Reverse(ctx context.Context, tx pgx.Tx, r verificationmodels.Reversal) (int64, error) {
	credits, err := v.Reversals.ReverseEngagement(ctx, tx, creditmodels.EngagementReversal{
		EngagementID: r.EngagementID, PartnerUserID: r.PartnerUserID, Reason: r.Reason,
	})
	switch {
	case errors.Is(err, creditmodels.ErrInsufficientCredits):
		return 0, verificationmodels.ErrCreditsSpent
	case errors.Is(err, creditmodels.ErrReversalNotCovered):
		return 0, verificationmodels.ErrReversalNotCovered
	}
	return credits, err
}
