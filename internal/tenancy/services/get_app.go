package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

func (t *Tenancy) GetApp(ctx context.Context, id string) (models.App, error) {
	return repository.FindApp(ctx, t.pool, id)
}
