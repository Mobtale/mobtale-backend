package models

import "time"

type BlockedBrand struct {
	BrandID   string
	Name      string
	BlockedAt time.Time
}
