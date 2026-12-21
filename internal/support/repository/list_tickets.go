package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

// An empty owner kind lists every owner's tickets, an empty status every
// status, and a nil after starts at the most recently changed.
const listTicketsSQL = `
	SELECT ` + ticketColumns + `
	FROM support_tickets
	WHERE ($1 = '' OR (owner_kind = $1 AND owner_id = $2))
	  AND ($3 = '' OR status = $3)
	  AND ($4::timestamptz IS NULL OR (updated_at, id) < ($4::timestamptz, $5::text))
	ORDER BY updated_at DESC, id DESC
	LIMIT $6`

func ListTickets(ctx context.Context, q Querier, owner models.Owner, status string, after *models.PageCursor, limit int) ([]models.Ticket, error) {
	var afterAt *time.Time
	var afterID string
	if after != nil {
		afterAt, afterID = &after.UpdatedAt, after.ID
	}
	rows, err := q.Query(ctx, listTicketsSQL, owner.Kind, owner.ID, status, afterAt, afterID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tickets := []models.Ticket{}
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		tickets = append(tickets, t)
	}
	return tickets, rows.Err()
}
