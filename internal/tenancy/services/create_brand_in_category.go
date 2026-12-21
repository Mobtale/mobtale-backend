package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/rules"
)

func (t *Tenancy) CreateBrandInCategory(ctx context.Context, name, category string) (models.Brand, error) {
	cleaned, err := rules.CleanName(name)
	if err != nil {
		return models.Brand{}, err
	}
	if !rules.IsBrandCategory(category) {
		return models.Brand{}, models.ErrInvalidCategory
	}
	brand, err := repository.InsertBrand(ctx, t.pool, models.Brand{ID: rules.NewID(models.IDPrefixBrand), Name: cleaned, Category: category})
	if err != nil {
		return models.Brand{}, fmt.Errorf("create brand: %w", err)
	}
	return brand, nil
}
