package services

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
	"github.com/Mobtale/mobtale-backend/internal/support/rules"
)

func (s *Support) newMessage(ticketID string, caller models.Caller, body string, at time.Time) models.Message {
	return models.Message{
		ID: rules.NewID(models.IDPrefixMessage), TicketID: ticketID, AuthorID: caller.UserID,
		AuthorName: caller.Name, FromMobtale: caller.Mobtale, Body: body, CreatedAt: at,
	}
}
