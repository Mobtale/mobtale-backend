package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/rules"
)

func (t *Tenancy) CreateBrand(ctx context.Context, name string) (models.Brand, error) {
	cleaned, err := rules.CleanName(name)
	if err != nil {
		return models.Brand{}, err
	}
	brand, err := repository.InsertBrand(ctx, t.pool, models.Brand{ID: rules.NewID(models.IDPrefixBrand), Name: cleaned})
	if err != nil {
		return models.Brand{}, fmt.Errorf("create brand: %w", err)
	}
	return brand, nil
}
