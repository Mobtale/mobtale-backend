package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// ListAppCredentials lists an app's API credentials, revoked ones too, oldest first.
func (t *Tenancy) ListAppCredentials(ctx context.Context, appID string) ([]models.APICredential, error) {
	if err := t.requireApp(ctx, appID); err != nil {
		return nil, err
	}
	credentials, err := repository.FindAppCredentials(ctx, t.pool, appID)
	if err != nil {
		return nil, fmt.Errorf("list api credentials: %w", err)
	}
	return credentials, nil
}
