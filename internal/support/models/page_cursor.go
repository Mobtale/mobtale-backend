package models

import "time"

// PageCursor is where the next page starts in the most-recently-changed-first list.
type PageCursor struct {
	UpdatedAt time.Time
	ID        string
}
