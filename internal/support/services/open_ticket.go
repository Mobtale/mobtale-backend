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

// OpenTicket opens a ticket for the caller's own brand or publisher, with its
// first message, and tells Mobtale.
func (s *Support) OpenTicket(ctx context.Context, caller models.Caller, t models.NewTicket, now time.Time) (models.Conversation, error) {
	if caller.Mobtale || caller.Owner.ID == "" {
		return models.Conversation{}, models.ErrMobtaleOpens
	}
	cleaned, err := rules.CleanTicket(t)
	if err != nil {
		return models.Conversation{}, err
	}
	at := now.UTC().Truncate(time.Microsecond)
	ticket := models.Ticket{
		ID: rules.NewID(models.IDPrefixTicket), Owner: caller.Owner, OpenedBy: caller.UserID,
		Subject: cleaned.Subject, Topic: cleaned.Topic, Status: models.StatusOpen, CreatedAt: at, UpdatedAt: at,
	}
	message := s.newMessage(ticket.ID, caller, cleaned.Body, at)
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := repository.InsertTicket(ctx, tx, ticket); err != nil {
			return fmt.Errorf("insert ticket: %w", err)
		}
		if err := repository.InsertMessage(ctx, tx, message); err != nil {
			return fmt.Errorf("insert message: %w", err)
		}
		return s.notify(ctx, tx, models.TicketChange{Ticket: ticket, Message: message, Opened: true})
	})
	if err != nil {
		return models.Conversation{}, err
	}
	return models.Conversation{Ticket: ticket, Messages: []models.Message{message}}, nil
}
