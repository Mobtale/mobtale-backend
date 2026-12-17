package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/repository"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

// offerGig records that the decision offered the offer at rank, creating its
// delivery unless the user already has an open one, and returns the gig the
// SDK is shown. An open delivery keeps the price and reward it was offered
// at, so the user is paid what they were first shown.
func (s *Decisioning) offerGig(ctx context.Context, tx pgx.Tx, record models.DecisionRecord, rank int, offer models.Offer, brandNames map[string]string) (models.Gig, error) {
	c := offer.Candidate
	var d models.Delivery
	if offer.Open != nil {
		d = *offer.Open
		c.PricePaise, c.RewardCredits = d.PricePaise, d.RewardCredits
	} else {
		d = models.Delivery{
			ID: rules.NewID(models.IDPrefixDelivery), DecisionID: record.ID, CampaignID: c.CampaignID,
			PartnerUserID: record.PartnerUserID, PublisherID: record.PublisherID, AppID: record.AppID,
			PlacementID: record.PlacementID, Environment: record.Environment, Rank: rank, PricePaise: c.PricePaise,
			RewardCredits: c.RewardCredits, ExpiresAt: record.CreatedAt.Add(s.settings.DeliveryTTL), CreatedAt: record.CreatedAt,
		}
		if err := repository.InsertDelivery(ctx, tx, d); err != nil {
			return models.Gig{}, fmt.Errorf("log delivery: %w", err)
		}
	}
	if err := repository.InsertDecisionGig(ctx, tx, record.ID, rank, d.ID); err != nil {
		return models.Gig{}, fmt.Errorf("log offered gig: %w", err)
	}
	return models.Gig{
		DeliveryToken:            rules.DeliveryToken(s.settings.SigningKey, d),
		DeliveryExpiresAt:        d.ExpiresAt,
		BrandName:                brandNames[c.BrandID],
		EstimatedDurationSeconds: rules.EstimatedDurationSeconds(c.VideoDurationMs),
		Candidate:                c,
	}, nil
}
