package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

func (t *Tenancy) GetPlacement(ctx context.Context, id string) (models.Placement, error) {
	return repository.FindPlacement(ctx, t.pool, id)
}
