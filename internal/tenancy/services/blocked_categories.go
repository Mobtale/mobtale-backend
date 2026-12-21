package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

func (t *Tenancy) BlockedCategories(ctx context.Context, publisherID string) ([]models.BlockedCategory, error) {
	found, err := repository.FindBlockedCategories(ctx, t.pool, publisherID)
	if err != nil {
		return nil, fmt.Errorf("list blocked categories: %w", err)
	}
	return found, nil
}
