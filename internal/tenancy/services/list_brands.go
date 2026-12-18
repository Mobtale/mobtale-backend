package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/rules"
)

// ListBrands returns one page of brands in id order.
func (t *Tenancy) ListBrands(ctx context.Context, req models.PageRequest) (models.BrandPage, error) {
	size := rules.PageSize(req.Limit, t.settings.PageSizeDefault, t.settings.PageSizeMax)
	// One extra row tells whether another page follows.
	brands, err := repository.ListBrands(ctx, t.pool, req.After, size+1)
	if err != nil {
		return models.BrandPage{}, fmt.Errorf("list brands: %w", err)
	}
	page := models.BrandPage{Brands: brands}
	if len(brands) > size {
		page.Brands = brands[:size]
		page.NextAfter = page.Brands[size-1].ID
	}
	return page, nil
}
