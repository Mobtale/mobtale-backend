package services

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/redemption/repository"
)

// ReservedPaise is what the user's open reservations hold at now, for the
// wallet's available balance.
func (s *Redemptions) ReservedPaise(ctx context.Context, partnerUserID string, now time.Time) (int64, error) {
	return repository.ReservedPaise(ctx, s.pool, partnerUserID, now)
}
