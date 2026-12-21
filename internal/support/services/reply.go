package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
	"github.com/Mobtale/mobtale-backend/internal/support/repository"
	"github.com/Mobtale/mobtale-backend/internal/support/rules"
)

// Reply adds the caller's message to a ticket they can see and tells the
// other side. Mobtale's reply makes it answered and the customer's makes it
// open, also when it was closed.
func (s *Support) Reply(ctx context.Context, caller models.Caller, ticketID, body string, now time.Time) (models.Conversation, error) {
	cleaned, err := rules.CleanBody(body)
	if err != nil {
		return models.Conversation{}, err
	}
	at := now.UTC().Truncate(time.Microsecond)
	var conversation models.Conversation
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		ticket, err := repository.LockTicket(ctx, tx, ticketID)
		if err != nil {
			return err
		}
		if !rules.CanSee(caller, ticket) {
			return models.ErrTicketNotFound
		}
		message := s.newMessage(ticket.ID, caller, cleaned, at)
		if err := repository.InsertMessage(ctx, tx, message); err != nil {
			return fmt.Errorf("insert message: %w", err)
		}
		ticket.Status, ticket.UpdatedAt = rules.StatusAfterReply(caller.Mobtale), at
		if err := repository.SetTicketStatus(ctx, tx, ticket.ID, ticket.Status, at); err != nil {
			return fmt.Errorf("set ticket status: %w", err)
		}
		if err := s.notify(ctx, tx, models.TicketChange{Ticket: ticket, Message: message}); err != nil {
			return err
		}
		messages, err := repository.ListMessages(ctx, tx, ticket.ID)
		if err != nil {
			return fmt.Errorf("list messages: %w", err)
		}
		conversation = models.Conversation{Ticket: ticket, Messages: messages}
		return nil
	})
	if err != nil {
		return models.Conversation{}, err
	}
	return conversation, nil
}
