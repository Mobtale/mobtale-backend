package models

import "time"

type Placement struct {
	ID        string
	AppID     string
	Name      string
	GigTypes  []string
	CreatedAt time.Time
}
