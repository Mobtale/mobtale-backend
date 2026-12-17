package app

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	decisioningmodels "github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
	verificationmodels "github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// VerificationDeliveries lets verification check, hold and complete
// deliveries with decisioning, so neither module imports the other.
type VerificationDeliveries struct {
	Decisioning *decisioningservices.Decisioning
}

func (v VerificationDeliveries) IssuedDelivery(ctx context.Context, token string, r verificationmodels.Requester) (verificationmodels.Delivery, error) {
	d, err := v.Decisioning.IssuedDelivery(ctx, token, decisioningmodels.Requester{
		SessionID: r.SessionID, PartnerUserID: r.PartnerUserID, PublisherID: r.PublisherID, AppID: r.AppID, Environment: r.Environment,
	})
	if errors.Is(err, decisioningmodels.ErrDeliveryInvalid) {
		return verificationmodels.Delivery{}, verificationmodels.ErrDeliveryInvalid
	}
	if err != nil {
		return verificationmodels.Delivery{}, err
	}
	return verificationmodels.Delivery{
		ID: d.ID, CampaignID: d.CampaignID, PartnerUserID: d.PartnerUserID, PublisherID: d.PublisherID, AppID: d.AppID,
		Environment: d.Environment, PricePaise: d.PricePaise, RewardCredits: d.RewardCredits, ExpiresAt: d.ExpiresAt,
	}, nil
}

func (v VerificationDeliveries) HoldDelivery(ctx context.Context, tx pgx.Tx, deliveryID string, until time.Time) error {
	return v.Decisioning.HoldDelivery(ctx, tx, deliveryID, until)
}

func (v VerificationDeliveries) CompleteDelivery(ctx context.Context, tx pgx.Tx, d verificationmodels.Delivery, now time.Time) error {
	err := v.Decisioning.CompleteDelivery(ctx, tx, decisioningmodels.Delivery{
		ID: d.ID, CampaignID: d.CampaignID, PartnerUserID: d.PartnerUserID, PublisherID: d.PublisherID, AppID: d.AppID,
		Environment: d.Environment, PricePaise: d.PricePaise, RewardCredits: d.RewardCredits,
	}, now)
	if errors.Is(err, decisioningmodels.ErrDailyCapReached) {
		return verificationmodels.ErrDailyCapReached
	}
	return err
}
