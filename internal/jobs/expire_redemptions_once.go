package jobs

import (
	"context"
	"log/slog"
	"time"

	redemptionservices "github.com/Mobtale/mobtale-backend/internal/redemption/services"
)

func expireRedemptionsOnce(ctx context.Context, log *slog.Logger, redemptions *redemptionservices.Redemptions, batch int) {
	expired, err := redemptions.ExpireReservations(ctx, time.Now(), batch)
	if err != nil {
		log.Error("expiring redemptions failed", "error", err)
		return
	}
	if expired > 0 {
		log.Info("expired redemptions released", "expired", expired)
	}
}
