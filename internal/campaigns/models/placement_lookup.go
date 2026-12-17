package models

import "context"

// PlacementLookup returns the gig types each placement accepts, keyed by id,
// leaving out ids that do not exist. Tenancy provides it.
type PlacementLookup interface {
	PlacementGigTypes(ctx context.Context, ids []string) (map[string][]string, error)
}
