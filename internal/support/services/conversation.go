package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
	"github.com/Mobtale/mobtale-backend/internal/support/repository"
	"github.com/Mobtale/mobtale-backend/internal/support/rules"
)

// Conversation is a ticket the caller can see with its messages. Another
// brand's or publisher's ticket reads as not found.
func (s *Support) Conversation(ctx context.Context, caller models.Caller, ticketID string) (models.Conversation, error) {
	ticket, err := repository.FindTicket(ctx, s.pool, ticketID)
	if err != nil {
		return models.Conversation{}, err
	}
	if !rules.CanSee(caller, ticket) {
		return models.Conversation{}, models.ErrTicketNotFound
	}
	messages, err := repository.ListMessages(ctx, s.pool, ticket.ID)
	if err != nil {
		return models.Conversation{}, fmt.Errorf("list messages: %w", err)
	}
	return models.Conversation{Ticket: ticket, Messages: messages}, nil
}
