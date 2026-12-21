package models

import "time"

type Announcement struct {
	ID        string
	Audience  string
	Title     string
	Body      string
	PostedBy  string
	CreatedAt time.Time
}
