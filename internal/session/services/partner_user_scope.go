package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
	"github.com/Mobtale/mobtale-backend/internal/session/repository"
)

// PartnerUserScope is the publisher and environment a user belongs to.
func (s *Sessions) PartnerUserScope(ctx context.Context, partnerUserID string) (models.PartnerUserScope, error) {
	return repository.FindPartnerUserScope(ctx, s.pool, partnerUserID)
}
