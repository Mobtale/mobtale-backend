package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// IssuedDelivery returns the delivery a signed deliveryId names when it was
// issued to this user, expired or not; anything else is ErrDeliveryInvalid.
// Verification uses it to find an engagement already started on a delivery
// that has since expired, and checks expiry itself otherwise.
func (s *Decisioning) IssuedDelivery(ctx context.Context, token string, r models.Requester) (models.Delivery, error) {
	return s.issuedDelivery(ctx, token, r)
}
