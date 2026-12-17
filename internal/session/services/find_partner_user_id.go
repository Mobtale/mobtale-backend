package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
	"github.com/Mobtale/mobtale-backend/internal/session/repository"
	"github.com/Mobtale/mobtale-backend/internal/session/rules"
)

// FindPartnerUserID resolves a partner backend's partnerUserRef to Mobtale's
// id for that user, without creating one: false means the partner has never
// sent this user, so the user has nothing yet.
func (s *Sessions) FindPartnerUserID(ctx context.Context, partner models.Partner, partnerUserRef string) (string, bool, error) {
	if err := rules.ValidatePartnerUserRef(partnerUserRef); err != nil {
		return "", false, err
	}
	id, found, err := repository.FindPartnerUser(ctx, s.pool, partner.PublisherID, partner.Environment, partnerUserRef)
	if err != nil {
		return "", false, fmt.Errorf("find partner user: %w", err)
	}
	return id, found, nil
}
