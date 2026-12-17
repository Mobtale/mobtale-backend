package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/repository"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

// Decide picks up to maxGigs campaigns for the requester's placement, signs a
// delivery for each and logs the decision, empty or not, in one transaction.
func (s *Decisioning) Decide(ctx context.Context, r models.Requester, req models.AdRequest) (models.Decision, error) {
	if strings.TrimSpace(req.PlacementID) == "" {
		return models.Decision{}, models.ErrInvalidPlacementID
	}
	maxGigs, err := rules.ResolveMaxGigs(req.MaxGigs, s.settings.MaxGigs)
	if err != nil {
		return models.Decision{}, err
	}
	placement, err := s.placements.Placement(ctx, req.PlacementID)
	if err != nil {
		return models.Decision{}, err
	}
	// Another app's placement reads as unknown, so ids do not leak across apps.
	if placement.AppID != r.AppID {
		return models.Decision{}, models.ErrPlacementNotFound
	}

	// Whole seconds, so the expiry signed into each delivery reads back the same.
	now := time.Now().UTC().Truncate(time.Second)
	candidates, err := s.campaigns.ServableCandidates(ctx, placement.ID, now)
	if err != nil {
		return models.Decision{}, fmt.Errorf("find candidates: %w", err)
	}
	eligible := make([]models.Candidate, 0, len(candidates))
	for _, c := range candidates {
		if rules.AcceptsGigType(placement, c.GigType) && rules.IsOnPace(c, now, s.settings.DayLocation, s.settings.PacingSlackBasisPoints) {
			eligible = append(eligible, c)
		}
	}
	chosen := rules.RankCandidates(eligible)
	chosen = chosen[:min(len(chosen), maxGigs)]

	brandNames, err := s.chosenBrandNames(ctx, chosen)
	if err != nil {
		return models.Decision{}, err
	}

	record := models.DecisionRecord{
		ID: rules.NewID(models.IDPrefixDecision), SessionID: r.SessionID, PartnerUserID: r.PartnerUserID,
		PublisherID: r.PublisherID, AppID: r.AppID, PlacementID: placement.ID, Environment: r.Environment,
		MaxGigs: maxGigs, CandidateCount: len(eligible), CreatedAt: now,
	}
	decision := models.Decision{ID: record.ID, Gigs: []models.Gig{}}
	if len(chosen) == 0 {
		retryAt := now.Add(s.settings.EmptyRetryAfter)
		record.EmptyReason, decision.EmptyReason, decision.RetryAt = models.EmptyReasonNoGigs, models.EmptyReasonNoGigs, &retryAt
	}
	deliveries := make([]models.Delivery, len(chosen))
	for i, c := range chosen {
		deliveries[i] = models.Delivery{
			ID: rules.NewID(models.IDPrefixDelivery), DecisionID: record.ID, CampaignID: c.CampaignID,
			PartnerUserID: r.PartnerUserID, PublisherID: r.PublisherID, AppID: r.AppID, PlacementID: placement.ID,
			Environment: r.Environment, Rank: i + 1, PricePaise: c.PricePaise, RewardCredits: c.RewardCredits,
			ExpiresAt: now.Add(s.settings.DeliveryTTL), CreatedAt: now,
		}
		decision.Gigs = append(decision.Gigs, models.Gig{
			DeliveryToken:            rules.DeliveryToken(s.settings.SigningKey, deliveries[i]),
			DeliveryExpiresAt:        deliveries[i].ExpiresAt,
			BrandName:                brandNames[c.BrandID],
			EstimatedDurationSeconds: rules.EstimatedDurationSeconds(c.VideoDurationMs),
			Candidate:                c,
		})
	}
	if err := s.logDecision(ctx, record, deliveries); err != nil {
		return models.Decision{}, err
	}
	return decision, nil
}

func (s *Decisioning) chosenBrandNames(ctx context.Context, chosen []models.Candidate) (map[string]string, error) {
	if len(chosen) == 0 {
		return nil, nil
	}
	ids := make([]string, len(chosen))
	for i, c := range chosen {
		ids[i] = c.BrandID
	}
	names, err := s.brands.BrandNames(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("read brand names: %w", err)
	}
	for _, id := range ids {
		if _, ok := names[id]; !ok {
			return nil, fmt.Errorf("brand %s of a servable campaign is missing", id)
		}
	}
	return names, nil
}

func (s *Decisioning) logDecision(ctx context.Context, record models.DecisionRecord, deliveries []models.Delivery) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin decision log: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := repository.InsertDecision(ctx, tx, record); err != nil {
		return fmt.Errorf("log decision: %w", err)
	}
	for _, d := range deliveries {
		if err := repository.InsertDelivery(ctx, tx, d); err != nil {
			return fmt.Errorf("log delivery: %w", err)
		}
	}
	return tx.Commit(ctx)
}
