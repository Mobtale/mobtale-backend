package models

import "time"

type Message struct {
	ID          string
	TicketID    string
	AuthorID    string
	AuthorName  string
	FromMobtale bool
	Body        string
	CreatedAt   time.Time
}
