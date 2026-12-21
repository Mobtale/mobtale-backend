package models

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// Notifier tells the other side of a ticket about a change, inside the
// change's own transaction.
type Notifier interface {
	TicketChanged(ctx context.Context, tx pgx.Tx, c TicketChange) error
}
