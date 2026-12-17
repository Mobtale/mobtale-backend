package jobs

import (
	"context"
	"log/slog"
	"time"

	creditservices "github.com/Mobtale/mobtale-backend/internal/credits/services"
)

// expireCreditsOnce logs counts and ledger account ids only, never users.
func expireCreditsOnce(ctx context.Context, log *slog.Logger, expiry *creditservices.Expiry, batch int) {
	counts, err := expiry.ExpireDue(ctx, time.Now(), batch)
	if err != nil {
		log.Error("expiring credits failed for some wallets", "error", err)
	}
	if counts.Wallets > 0 {
		log.Info("expired old credits", "wallets", counts.Wallets, "expired_paise", counts.ExpiredPaise)
	}
}
