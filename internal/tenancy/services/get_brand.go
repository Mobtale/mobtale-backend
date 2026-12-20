package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

func (t *Tenancy) GetBrand(ctx context.Context, id string) (models.Brand, error) {
	return repository.FindBrand(ctx, t.pool, id)
}
