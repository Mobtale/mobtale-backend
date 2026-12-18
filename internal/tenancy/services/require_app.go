package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

func (t *Tenancy) requireApp(ctx context.Context, appID string) error {
	exists, err := repository.AppExists(ctx, t.pool, appID)
	if err != nil {
		return fmt.Errorf("check app: %w", err)
	}
	if !exists {
		return models.ErrAppNotFound
	}
	return nil
}
