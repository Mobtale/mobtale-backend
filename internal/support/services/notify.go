package services

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

func (s *Support) notify(ctx context.Context, tx pgx.Tx, c models.TicketChange) error {
	if s.notifier == nil {
		return nil
	}
	return s.notifier.TicketChanged(ctx, tx, c)
}
