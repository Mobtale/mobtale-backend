package pilot

import (
	"context"
	"fmt"
	"net/http"

	webhookmodels "github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// EndCampaign ends the seeded campaign, which refunds what is left of its
// budget, and waits for the partner to be told it stopped.
func (r *Run) EndCampaign(ctx context.Context) error {
	var ended struct {
		Status string `json:"status"`
	}
	if err := r.admin(ctx, http.MethodPost, "/v1/admin/campaigns/"+r.campaignID+"/end", nil, http.StatusOK, &ended); err != nil {
		return err
	}
	if ended.Status != "ended" {
		return fmt.Errorf("end: status %q, want ended", ended.Status)
	}

	ctx, cancel := context.WithTimeout(ctx, r.settings.WaitTimeout)
	defer cancel()
	_, err := r.webhooks.WaitFor(ctx, webhookmodels.EventCampaignPaused, func(e ReceivedWebhook) bool {
		return e.Data["campaignId"] == r.campaignID && e.Data["status"] == "ended"
	})
	return err
}
