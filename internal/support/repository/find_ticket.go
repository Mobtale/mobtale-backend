package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

const ticketColumns = `id, owner_kind, owner_id, opened_by, subject, topic, status, created_at, updated_at`

const findTicketSQL = `SELECT ` + ticketColumns + ` FROM support_tickets WHERE id = $1`

const lockTicketSQL = findTicketSQL + ` FOR UPDATE`

func FindTicket(ctx context.Context, q Querier, ticketID string) (models.Ticket, error) {
	return scanTicket(q.QueryRow(ctx, findTicketSQL, ticketID))
}

// LockTicket reads the ticket and holds it until the transaction ends, so
// two replies change its status one after the other.
func LockTicket(ctx context.Context, q Querier, ticketID string) (models.Ticket, error) {
	return scanTicket(q.QueryRow(ctx, lockTicketSQL, ticketID))
}

func scanTicket(row pgx.Row) (models.Ticket, error) {
	var t models.Ticket
	err := row.Scan(&t.ID, &t.Owner.Kind, &t.Owner.ID, &t.OpenedBy, &t.Subject, &t.Topic, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Ticket{}, models.ErrTicketNotFound
	}
	return t, err
}
