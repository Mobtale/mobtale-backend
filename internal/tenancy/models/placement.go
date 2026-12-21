package models

import "time"

type Placement struct {
	ID        string
	AppID     string
	Name      string
	GigTypes  []string
	CreatedAt time.Time
	// PausedAt is set while the publisher has the placement paused.
	PausedAt *time.Time
}
