package services

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

// Cancel releases a reservation's credits. A cancelled or expired redemption
// is returned unchanged; a confirmed one is ErrNotReserved.
func (s *Redemptions) Cancel(ctx context.Context, c models.Caller, id string, now time.Time) (models.Redemption, error) {
	return s.decide(ctx, c, id, now, func(_ context.Context, _ pgx.Tx, _ models.Redemption, status string) (string, error) {
		switch status {
		case models.StatusReserved:
			return models.StatusCancelled, nil
		case models.StatusConfirmed:
			return "", models.ErrNotReserved
		default:
			return "", nil
		}
	})
}
