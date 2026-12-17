package models

import "time"

type App struct {
	ID          string
	PublisherID string
	Name        string
	Platform    string
	CreatedAt   time.Time
}
