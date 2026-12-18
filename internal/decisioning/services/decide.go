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

// Decide picks up to maxGigs campaigns for the requester's placement and logs
// the decision, empty or not, in one transaction. A campaign the user already
// has an open delivery for is offered again with that delivery; any other
// gets a new signed delivery, whose price a live campaign holds until the
// delivery expires or is completed. While Mobtale has stopped delivery the
// decision is empty with PAUSED.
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
	stopped, err := s.control.DeliveryStopped(ctx)
	if err != nil {
		return models.Decision{}, fmt.Errorf("read delivery control: %w", err)
	}
	var candidates []models.Candidate
	var brandNames map[string]string
	if !stopped {
		candidates, err = s.allowedCandidates(ctx, r.PublisherID, placement, now)
		if err != nil {
			return models.Decision{}, err
		}
		brandNames, err = s.brandNamesOf(ctx, candidates)
		if err != nil {
			return models.Decision{}, err
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return models.Decision{}, fmt.Errorf("begin decision: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := repository.LockPartnerUser(ctx, tx, r.PartnerUserID); err != nil {
		return models.Decision{}, fmt.Errorf("lock user: %w", err)
	}
	recent, err := repository.CountRecentDecisions(ctx, tx, r.PartnerUserID, now.Add(-s.settings.RateWindow))
	if err != nil {
		return models.Decision{}, fmt.Errorf("count recent ad requests: %w", err)
	}
	if err := rules.CheckRateLimit(recent, s.settings.RequestLimit, s.settings.RateWindow, now); err != nil {
		return models.Decision{}, err
	}

	record := models.DecisionRecord{
		ID: rules.NewID(models.IDPrefixDecision), SessionID: r.SessionID, PartnerUserID: r.PartnerUserID,
		PublisherID: r.PublisherID, AppID: r.AppID, PlacementID: placement.ID, Environment: r.Environment,
		MaxGigs: maxGigs, CreatedAt: now,
	}
	decision := models.Decision{ID: record.ID, Gigs: []models.Gig{}}
	dayStart, dayEnd := rules.DayBounds(now, s.settings.DayLocation)
	completedToday, err := repository.CountCompletionsSince(ctx, tx, r.PartnerUserID, dayStart)
	if err != nil {
		return models.Decision{}, fmt.Errorf("count today's completions: %w", err)
	}
	var offers []models.Offer
	switch {
	case stopped:
		retryAt := now.Add(s.settings.EmptyRetryAfter)
		record.EmptyReason, decision.EmptyReason, decision.RetryAt = models.EmptyReasonPaused, models.EmptyReasonPaused, &retryAt
	case rules.HasReachedCap(completedToday, s.settings.UserDailyCompletionCap):
		retryAt := dayEnd.UTC()
		record.EmptyReason, decision.EmptyReason, decision.RetryAt = models.EmptyReasonDailyCapReached, models.EmptyReasonDailyCapReached, &retryAt
	default:
		offers, err = s.chooseOffers(ctx, tx, r, placement.ID, candidates, dayStart, now)
		if err != nil {
			return models.Decision{}, err
		}
		record.CandidateCount = len(offers)
		offers = offers[:min(len(offers), maxGigs)]
		if len(offers) == 0 {
			retryAt := now.Add(s.settings.EmptyRetryAfter)
			record.EmptyReason, decision.EmptyReason, decision.RetryAt = models.EmptyReasonNoGigs, models.EmptyReasonNoGigs, &retryAt
		}
	}

	if err := repository.InsertDecision(ctx, tx, record); err != nil {
		return models.Decision{}, fmt.Errorf("log decision: %w", err)
	}
	for i, offer := range offers {
		gig, err := s.offerGig(ctx, tx, record, i+1, offer, brandNames)
		if err != nil {
			return models.Decision{}, err
		}
		decision.Gigs = append(decision.Gigs, gig)
	}
	if err := tx.Commit(ctx); err != nil {
		return models.Decision{}, fmt.Errorf("commit decision: %w", err)
	}
	return decision, nil
}
