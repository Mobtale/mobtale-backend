package services

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/redemption/repository"
)

// ExpireReservations marks up to batch reservations past their expiry as
// expired. They stopped holding credits at expiry already; this keeps the
// rows true for reports.
func (s *Redemptions) ExpireReservations(ctx context.Context, now time.Time, batch int) (int64, error) {
	return repository.ExpireReservations(ctx, s.pool, now, batch)
}
