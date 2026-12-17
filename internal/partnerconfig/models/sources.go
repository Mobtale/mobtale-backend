package models

import "context"

// Placements lists an app's placements. The app wires it to tenancy.
type Placements interface {
	AppPlacements(ctx context.Context, appID string) ([]Placement, error)
}

// BlockedBrands lists the brands a publisher keeps out of its apps.
type BlockedBrands interface {
	BlockedBrandIDs(ctx context.Context, publisherID string) ([]string, error)
}
