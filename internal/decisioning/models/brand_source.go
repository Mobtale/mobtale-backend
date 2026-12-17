package models

import "context"

type BrandSource interface {
	BrandNames(ctx context.Context, ids []string) (map[string]string, error)
	// BlockedBrandIDs lists the brands a publisher does not want in its apps.
	BlockedBrandIDs(ctx context.Context, publisherID string) ([]string, error)
}
