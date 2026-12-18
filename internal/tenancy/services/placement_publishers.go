package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// PlacementPublishers maps each placement to the publisher whose app it is
// in, leaving out ids that do not exist.
func (t *Tenancy) PlacementPublishers(ctx context.Context, ids []string) (map[string]string, error) {
	return repository.FindPlacementPublishers(ctx, t.pool, ids)
}
