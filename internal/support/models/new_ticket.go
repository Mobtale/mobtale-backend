package models

// NewTicket opens a ticket; Body is its first message.
type NewTicket struct {
	Subject string
	Topic   string
	Body    string
}
