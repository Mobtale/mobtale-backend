package jobs

import (
	"context"
	"log/slog"

	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
)

func expireCampaignsOnce(ctx context.Context, log *slog.Logger, campaigns *campaignservices.Campaigns, batch int) {
	ended, err := campaigns.EndExpiredCampaigns(ctx, batch)
	if err != nil {
		log.Error("ending expired campaigns failed", "error", err, "ended", ended)
		return
	}
	if ended > 0 {
		log.Info("expired campaigns ended and refunded", "ended", ended)
	}
}
