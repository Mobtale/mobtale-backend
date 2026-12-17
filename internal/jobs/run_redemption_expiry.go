package jobs

import (
	"context"
	"log/slog"
	"time"

	redemptionservices "github.com/Mobtale/mobtale-backend/internal/redemption/services"
)

// RunRedemptionExpiry marks reservations past their expiry as expired, once
// at start and then every interval.
func RunRedemptionExpiry(ctx context.Context, log *slog.Logger, redemptions *redemptionservices.Redemptions, interval time.Duration, batch int) {
	expireRedemptionsOnce(ctx, log, redemptions, batch)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			expireRedemptionsOnce(ctx, log, redemptions, batch)
		}
	}
}
