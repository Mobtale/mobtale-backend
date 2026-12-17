package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/repository"
)

// HoldDelivery keeps a delivery's price held against its campaign's budget
// until at least until, inside the caller's transaction. Verification calls
// it when the user starts the gig, so a completion that arrives after the
// delivery expired can still be paid.
func (s *Decisioning) HoldDelivery(ctx context.Context, tx pgx.Tx, deliveryID string, until time.Time) error {
	if err := repository.HoldDelivery(ctx, tx, deliveryID, until); err != nil {
		return fmt.Errorf("hold delivery: %w", err)
	}
	return nil
}
