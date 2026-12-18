package models

import "context"

// PlacementLookup answers questions about placements by id, leaving out ids
// that do not exist: the gig types each accepts, and the publisher whose app
// holds each. Tenancy provides it.
type PlacementLookup interface {
	PlacementGigTypes(ctx context.Context, ids []string) (map[string][]string, error)
	PlacementPublishers(ctx context.Context, ids []string) (map[string]string, error)
}
