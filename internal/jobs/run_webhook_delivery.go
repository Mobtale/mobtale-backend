package jobs

import (
	"context"
	"log/slog"
	"time"

	webhookservices "github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

// RunWebhookDelivery sends due webhooks, once at start and then every interval.
func RunWebhookDelivery(ctx context.Context, log *slog.Logger, webhooks *webhookservices.Webhooks, interval time.Duration, batch int) {
	deliverWebhooksOnce(ctx, log, webhooks, batch)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			deliverWebhooksOnce(ctx, log, webhooks, batch)
		}
	}
}
