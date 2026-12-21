package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

const insertTicketSQL = `
	INSERT INTO support_tickets (id, owner_kind, owner_id, opened_by, subject, topic, status, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

func InsertTicket(ctx context.Context, q Querier, t models.Ticket) error {
	_, err := q.Exec(ctx, insertTicketSQL, t.ID, t.Owner.Kind, t.Owner.ID, t.OpenedBy, t.Subject, t.Topic, t.Status, t.CreatedAt, t.UpdatedAt)
	return err
}
