package models

import "time"

type Ticket struct {
	ID        string
	Owner     Owner
	OpenedBy  string
	Subject   string
	Topic     string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}
