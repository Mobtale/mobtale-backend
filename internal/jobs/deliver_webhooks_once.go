package jobs

import (
	"context"
	"log/slog"
	"time"

	webhookservices "github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

// deliverWebhooksOnce logs counts only: event bodies name partner users.
func deliverWebhooksOnce(ctx context.Context, log *slog.Logger, webhooks *webhookservices.Webhooks, batch int) {
	counts, err := webhooks.DeliverDue(ctx, time.Now, batch)
	if err != nil {
		log.Error("delivering webhooks failed", "error", err)
	}
	if counts.Delivered+counts.Retried+counts.Failed+counts.Skipped > 0 {
		log.Info("webhooks sent", "delivered", counts.Delivered, "retrying", counts.Retried, "failed", counts.Failed, "no_endpoint", counts.Skipped)
	}
}
