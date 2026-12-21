package repository

import (
	"context"
	"time"
)

const setTicketStatusSQL = `UPDATE support_tickets SET status = $2, updated_at = $3 WHERE id = $1`

func SetTicketStatus(ctx context.Context, q Querier, ticketID, status string, at time.Time) error {
	_, err := q.Exec(ctx, setTicketStatusSQL, ticketID, status, at)
	return err
}
