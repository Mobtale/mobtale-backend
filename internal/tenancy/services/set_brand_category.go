package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/rules"
)

// SetBrandCategory moves a brand to another category; publishers that block
// the new category stop showing its gigs from the next ad request on.
func (t *Tenancy) SetBrandCategory(ctx context.Context, brandID, category string) (models.Brand, error) {
	if !rules.IsBrandCategory(category) {
		return models.Brand{}, models.ErrInvalidCategory
	}
	if err := repository.UpdateBrandCategory(ctx, t.pool, brandID, category); err != nil {
		return models.Brand{}, fmt.Errorf("set brand category: %w", err)
	}
	return t.GetBrand(ctx, brandID)
}
