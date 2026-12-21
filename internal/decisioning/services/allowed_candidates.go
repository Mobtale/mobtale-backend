package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

// allowedCandidates is the campaigns that may serve on the placement now,
// less those of a gig type the placement does not take and those of brands
// the publisher blocks. A paused placement allows none.
func (s *Decisioning) allowedCandidates(ctx context.Context, publisherID string, placement models.Placement, now time.Time) ([]models.Candidate, error) {
	if placement.Paused {
		return []models.Candidate{}, nil
	}
	candidates, err := s.campaigns.ServableCandidates(ctx, placement.ID, now)
	if err != nil {
		return nil, fmt.Errorf("find candidates: %w", err)
	}
	blocked, err := s.brands.BlockedBrandIDs(ctx, publisherID)
	if err != nil {
		return nil, fmt.Errorf("read blocked brands: %w", err)
	}
	blockedSet := make(map[string]bool, len(blocked))
	for _, id := range blocked {
		blockedSet[id] = true
	}
	allowed := make([]models.Candidate, 0, len(candidates))
	for _, c := range candidates {
		if rules.AcceptsGigType(placement, c.GigType) && !blockedSet[c.BrandID] {
			allowed = append(allowed, c)
		}
	}
	return allowed, nil
}
