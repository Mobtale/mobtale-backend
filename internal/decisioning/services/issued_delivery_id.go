package services

import (
	"context"
	"errors"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// IssuedDeliveryID returns the id of the delivery a signed deliveryId names
// when it was issued to this user, expired or not, and false otherwise.
// Analytics events use it to link a report to its gig.
func (s *Decisioning) IssuedDeliveryID(ctx context.Context, token string, r models.Requester) (string, bool, error) {
	delivery, err := s.issuedDelivery(ctx, token, r)
	if errors.Is(err, models.ErrDeliveryInvalid) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return delivery.ID, true, nil
}
