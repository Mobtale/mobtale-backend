package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// BrandNames returns each brand's name keyed by brand id. Unknown ids are
// left out.
func (t *Tenancy) BrandNames(ctx context.Context, ids []string) (map[string]string, error) {
	return repository.FindBrandNames(ctx, t.pool, ids)
}
