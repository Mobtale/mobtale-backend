package models

import "context"

type BrandSource interface {
	BrandNames(ctx context.Context, ids []string) (map[string]string, error)
}
