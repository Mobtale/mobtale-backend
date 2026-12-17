package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/rules"
)

func (t *Tenancy) AuthenticatePartner(ctx context.Context, secret string) (models.PartnerIdentity, error) {
	if secret == "" {
		return models.PartnerIdentity{}, models.ErrInvalidSecret
	}
	partner, err := repository.FindPartnerBySecretHash(ctx, t.pool, rules.HashSecret(secret))
	if err != nil {
		return models.PartnerIdentity{}, fmt.Errorf("authenticate partner: %w", err)
	}
	return partner, nil
}
