package models

// TicketFilter asks for one page of tickets, most recently changed first. An
// empty Status lists every status; an empty Cursor starts at the newest; a
// Limit of 0 means the default size.
type TicketFilter struct {
	Status string
	Cursor string
	Limit  int
}
