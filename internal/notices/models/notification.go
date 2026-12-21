package models

import "time"

type Notification struct {
	ID        string
	Owner     Owner
	Kind      string
	Title     string
	Body      string
	Link      string
	CreatedAt time.Time
}
