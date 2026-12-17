package models

import "time"

type Publisher struct {
	ID        string
	Name      string
	CreatedAt time.Time
}
