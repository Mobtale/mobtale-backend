package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

// CreateBrand creates a brand in the category other.
func (t *Tenancy) CreateBrand(ctx context.Context, name string) (models.Brand, error) {
	return t.CreateBrandInCategory(ctx, name, models.CategoryOther)
}
