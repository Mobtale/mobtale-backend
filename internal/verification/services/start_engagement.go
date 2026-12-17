package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
	"github.com/Mobtale/mobtale-backend/internal/verification/repository"
	"github.com/Mobtale/mobtale-backend/internal/verification/rules"
)

// StartEngagement records that the user started a delivered gig, at the
// server's time. Starting the same delivery again returns the original
// engagement, even after the delivery expired. A new start needs an unexpired
// delivery of a running campaign, and keeps the delivery's price held until
// the start token expires.
func (v *Verification) StartEngagement(ctx context.Context, deliveryToken string, r models.Requester, now time.Time) (models.Started, error) {
	if deliveryToken == "" {
		return models.Started{}, models.ErrMissingDeliveryID
	}
	delivery, err := v.deliveries.IssuedDelivery(ctx, deliveryToken, r)
	if err != nil {
		return models.Started{}, err
	}
	if started, ok, err := v.existingStart(ctx, delivery.ID); err != nil || ok {
		return started, err
	}
	if !now.Before(delivery.ExpiresAt) {
		return models.Started{}, models.ErrDeliveryInvalid
	}
	terms, err := v.campaigns.CampaignTerms(ctx, delivery.CampaignID)
	if err != nil {
		return models.Started{}, fmt.Errorf("campaign terms: %w", err)
	}
	if !terms.Active {
		return models.Started{}, models.ErrCampaignNotActive
	}
	// The database keeps microseconds; the start token signs what it keeps.
	startedAt := now.Truncate(time.Microsecond)
	e := models.Engagement{
		ID: rules.NewEngagementID(), DeliveryID: delivery.ID, CampaignID: delivery.CampaignID,
		PartnerUserID: delivery.PartnerUserID, PublisherID: delivery.PublisherID, AppID: delivery.AppID,
		Environment: delivery.Environment, DeviceIDHash: rules.HashDeviceID(r.DeviceID),
		PricePaise: delivery.PricePaise, RewardCredits: delivery.RewardCredits, Status: models.StatusStarted,
		StartedAt: startedAt, StartTokenExpiresAt: startedAt.Add(v.settings.StartTokenTTL),
	}
	inserted := false
	err = pgx.BeginFunc(ctx, v.pool, func(tx pgx.Tx) error {
		inserted, err = repository.InsertEngagement(ctx, tx, e)
		if err != nil || !inserted {
			return err
		}
		return v.deliveries.HoldDelivery(ctx, tx, delivery.ID, e.StartTokenExpiresAt)
	})
	if err != nil {
		return models.Started{}, fmt.Errorf("start engagement: %w", err)
	}
	if !inserted {
		// Another start of this delivery won the race; return its engagement.
		started, _, err := v.existingStart(ctx, delivery.ID)
		return started, err
	}
	return models.Started{Engagement: e, StartToken: rules.StartToken(v.settings.SigningKey, e), Created: true}, nil
}

func (v *Verification) existingStart(ctx context.Context, deliveryID string) (models.Started, bool, error) {
	e, err := repository.FindEngagementByDelivery(ctx, v.pool, deliveryID)
	if errors.Is(err, models.ErrEngagementNotFound) {
		return models.Started{}, false, nil
	}
	if err != nil {
		return models.Started{}, false, fmt.Errorf("find engagement: %w", err)
	}
	return models.Started{Engagement: e, StartToken: rules.StartToken(v.settings.SigningKey, e)}, true, nil
}
