package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

func (t *Tenancy) GetPublisher(ctx context.Context, id string) (models.Publisher, error) {
	return repository.FindPublisher(ctx, t.pool, id)
}
