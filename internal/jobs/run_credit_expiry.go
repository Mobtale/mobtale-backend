package jobs

import (
	"context"
	"log/slog"
	"time"

	creditservices "github.com/Mobtale/mobtale-backend/internal/credits/services"
)

// RunCreditExpiry expires credits that outlived their lifetime, once at start
// and then every interval.
func RunCreditExpiry(ctx context.Context, log *slog.Logger, expiry *creditservices.Expiry, interval time.Duration, batch int) {
	expireCreditsOnce(ctx, log, expiry, batch)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			expireCreditsOnce(ctx, log, expiry, batch)
		}
	}
}
