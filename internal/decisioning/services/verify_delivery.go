package services

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// VerifyDelivery checks a deliveryId from the SDK as issuedDelivery does and
// also that it has not expired at now.
func (s *Decisioning) VerifyDelivery(ctx context.Context, token string, r models.Requester, now time.Time) (models.Delivery, error) {
	delivery, err := s.issuedDelivery(ctx, token, r)
	if err != nil {
		return models.Delivery{}, err
	}
	if !now.Before(delivery.ExpiresAt) {
		return models.Delivery{}, models.ErrDeliveryInvalid
	}
	return delivery, nil
}
