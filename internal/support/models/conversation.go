package models

// Conversation is a ticket with its messages, oldest first.
type Conversation struct {
	Ticket   Ticket
	Messages []Message
}
