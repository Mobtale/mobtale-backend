package rules

import (
	"slices"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func IsBrandCategory(category string) bool {
	return slices.Contains(models.BrandCategories, category)
}
