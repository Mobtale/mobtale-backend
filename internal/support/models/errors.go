package models

import "errors"

var (
	ErrInvalidTicket  = errors.New("a ticket needs a subject of 1 to 150 characters, a topic of integration, payments, campaigns, account or other, and a message of 1 to 5000 characters")
	ErrInvalidMessage = errors.New("a message needs 1 to 5000 characters")
	ErrInvalidStatus  = errors.New("status must be open, answered or closed")
	ErrInvalidCursor  = errors.New("cursor is not one this list gave out")
	ErrTicketNotFound = errors.New("ticket not found")
	ErrMobtaleOpens   = errors.New("Mobtale answers tickets; brand and publisher users open them")
)
