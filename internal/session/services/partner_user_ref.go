package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/session/repository"
)

// PartnerUserRef turns Mobtale's id for a user back into the partner's own
// ref, so messages to the partner name users the way the partner does.
func (s *Sessions) PartnerUserRef(ctx context.Context, partnerUserID string) (string, error) {
	return repository.FindPartnerUserRef(ctx, s.pool, partnerUserID)
}
