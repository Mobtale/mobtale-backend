package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// PlacementGigTypes returns the gig types each placement accepts, keyed by
// placement id. Unknown ids are left out.
func (t *Tenancy) PlacementGigTypes(ctx context.Context, ids []string) (map[string][]string, error) {
	return repository.FindPlacementGigTypes(ctx, t.pool, ids)
}
