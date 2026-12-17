package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

func (t *Tenancy) RevokeAPICredential(ctx context.Context, credentialID string) (models.APICredential, error) {
	credential, err := repository.RevokeAPICredential(ctx, t.pool, credentialID)
	if err != nil {
		return models.APICredential{}, fmt.Errorf("revoke API credential: %w", err)
	}
	return credential, nil
}
