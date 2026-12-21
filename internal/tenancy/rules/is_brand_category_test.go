package rules

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestIsBrandCategory(t *testing.T) {
	for _, category := range models.BrandCategories {
		if !IsBrandCategory(category) {
			t.Errorf("%q not a category", category)
		}
	}
	for _, category := range []string{"", "Gaming", "betting"} {
		if IsBrandCategory(category) {
			t.Errorf("%q is a category", category)
		}
	}
}
