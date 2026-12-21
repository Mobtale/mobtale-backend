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

// CloseTicket closes a ticket the caller can see. Closing a closed ticket
// changes nothing.
func (s *Support) CloseTicket(ctx context.Context, caller models.Caller, ticketID string, now time.Time) (models.Ticket, error) {
	at := now.UTC().Truncate(time.Microsecond)
	var closed models.Ticket
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		ticket, err := repository.LockTicket(ctx, tx, ticketID)
		if err != nil {
			return err
		}
		if !rules.CanSee(caller, ticket) {
			return models.ErrTicketNotFound
		}
		if ticket.Status != models.StatusClosed {
			ticket.Status, ticket.UpdatedAt = models.StatusClosed, at
			if err := repository.SetTicketStatus(ctx, tx, ticket.ID, ticket.Status, at); err != nil {
				return fmt.Errorf("close ticket: %w", err)
			}
		}
		closed = ticket
		return nil
	})
	if err != nil {
		return models.Ticket{}, err
	}
	return closed, nil
}
