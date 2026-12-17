package models

import "time"

// PageCursor is where the next page starts in the newest-first list.
type PageCursor struct {
	CreatedAt time.Time
	ID        string
}
