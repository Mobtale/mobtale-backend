package services

import (
	"context"
	"crypto/hmac"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/repository"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

// issuedDelivery checks that a deliveryId is well formed, known, signed by
// this server with the terms on record, and issued to this session's user
// and app. Every failure is ErrDeliveryInvalid so the caller learns nothing
// about which check failed.
func (s *Decisioning) issuedDelivery(ctx context.Context, token string, r models.Requester) (models.Delivery, error) {
	id, mac, err := rules.ParseDeliveryToken(token)
	if err != nil {
		return models.Delivery{}, err
	}
	delivery, err := repository.FindDelivery(ctx, s.pool, id)
	if err != nil {
		return models.Delivery{}, err
	}
	if !hmac.Equal(mac, rules.DeliveryMAC(s.settings.SigningKey, delivery)) || !rules.IsIssuedTo(delivery, r) {
		return models.Delivery{}, models.ErrDeliveryInvalid
	}
	return delivery, nil
}
