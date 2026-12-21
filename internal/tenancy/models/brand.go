package models

import "time"

type Brand struct {
	ID        string
	Name      string
	Category  string
	CreatedAt time.Time
}
