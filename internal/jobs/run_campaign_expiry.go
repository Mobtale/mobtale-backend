package jobs

import (
	"context"
	"log/slog"
	"time"

	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
)

// RunCampaignExpiry ends campaigns whose end time has passed, refunding what
// is left of each budget, once at start and then every interval.
func RunCampaignExpiry(ctx context.Context, log *slog.Logger, campaigns *campaignservices.Campaigns, interval time.Duration, batch int) {
	expireCampaignsOnce(ctx, log, campaigns, batch)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			expireCampaignsOnce(ctx, log, campaigns, batch)
		}
	}
}
