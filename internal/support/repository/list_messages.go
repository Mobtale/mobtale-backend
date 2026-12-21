package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

const listMessagesSQL = `
	SELECT id, ticket_id, author_id, author_name, from_mobtale, body, created_at
	FROM support_messages
	WHERE ticket_id = $1
	ORDER BY created_at, id`

// Oldest first.
func ListMessages(ctx context.Context, q Querier, ticketID string) ([]models.Message, error) {
	rows, err := q.Query(ctx, listMessagesSQL, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	messages := []models.Message{}
	for rows.Next() {
		var m models.Message
		if err := rows.Scan(&m.ID, &m.TicketID, &m.AuthorID, &m.AuthorName, &m.FromMobtale, &m.Body, &m.CreatedAt); err != nil {
			return nil, err
		}
		messages = append(messages, m)
	}
	return messages, rows.Err()
}
