package models

// TicketChange is a ticket just opened or replied to, with the message that did it.
type TicketChange struct {
	Ticket  Ticket
	Message Message
	Opened  bool
}
