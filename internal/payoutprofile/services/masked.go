package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/repository"
)

// Masked is a publisher's details as anyone on its team, or Mobtale, may see
// them: no number in full, and no key needed.
func (s *PayoutProfiles) Masked(ctx context.Context, publisherID string) (models.MaskedProfile, error) {
	p, err := repository.FindProfile(ctx, s.pool, publisherID)
	if err != nil {
		return models.MaskedProfile{}, err
	}
	return maskedOf(p), nil
}
