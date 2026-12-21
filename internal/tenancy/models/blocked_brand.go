package models

import "time"

type BlockedBrand struct {
	BrandID   string
	Name      string
	Category  string
	BlockedAt time.Time
}
