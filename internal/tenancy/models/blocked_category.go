package models

import "time"

type BlockedCategory struct {
	Category  string
	BlockedAt time.Time
}
