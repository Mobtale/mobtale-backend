package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

const insertMessageSQL = `
	INSERT INTO support_messages (id, ticket_id, author_id, author_name, from_mobtale, body, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7)`

func InsertMessage(ctx context.Context, q Querier, m models.Message) error {
	_, err := q.Exec(ctx, insertMessageSQL, m.ID, m.TicketID, m.AuthorID, m.AuthorName, m.FromMobtale, m.Body, m.CreatedAt)
	return err
}
