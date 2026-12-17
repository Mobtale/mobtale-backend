package services

import (
	"context"
	"crypto/hmac"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/repository"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

// VerifyDelivery checks a deliveryId from the SDK: well formed, known, signed
// by this server with the terms on record, issued to this session's user and
// app, and not expired at now. Every failure is ErrDeliveryInvalid so the
// caller learns nothing about which check failed.
func (s *Decisioning) VerifyDelivery(ctx context.Context, token string, r models.Requester, now time.Time) (models.Delivery, error) {
	id, mac, err := rules.ParseDeliveryToken(token)
	if err != nil {
		return models.Delivery{}, err
	}
	delivery, err := repository.FindDelivery(ctx, s.pool, id)
	if err != nil {
		return models.Delivery{}, err
	}
	if !hmac.Equal(mac, rules.DeliveryMAC(s.settings.SigningKey, delivery)) || !rules.IsDeliveryFor(delivery, r, now) {
		return models.Delivery{}, models.ErrDeliveryInvalid
	}
	return delivery, nil
}
