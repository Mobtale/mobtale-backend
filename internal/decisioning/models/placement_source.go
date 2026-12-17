package models

import "context"

// PlacementSource returns ErrPlacementNotFound for an unknown placement.
type PlacementSource interface {
	Placement(ctx context.Context, id string) (Placement, error)
}
