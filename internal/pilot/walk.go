package pilot

import (
	"context"
	"fmt"
	"log/slog"
)

// Walk runs every step in order and stops at the first that fails. Logs
// carry ids only, never the pretend user's reference.
func (r *Run) Walk(ctx context.Context, log *slog.Logger) error {
	steps := []struct {
		name string
		do   func(context.Context) error
	}{
		{"seed tenants and a funded campaign", r.Seed},
		{"connect the partner's webhooks", r.ConnectWebhooks},
		{"play a gig from session to completion", r.PlayGig},
		{"check the reward reached the wallet", r.CheckEarned},
		{"send SDK events", r.SendEvents},
		{"redeem part of the reward", r.Redeem},
		{"receive signed money webhooks", r.AwaitMoneyWebhooks},
		{"end the campaign", r.EndCampaign},
		{"settle the publisher", r.SettlePublisher},
		{"see events in the daily report", r.AwaitEventRollup},
	}
	for i, step := range steps {
		if err := step.do(ctx); err != nil {
			return fmt.Errorf("step %d, %s: %w", i+1, step.name, err)
		}
		log.Info("pilot step passed", "step", i+1, "name", step.name, "run", r.runID)
	}
	if rejected := r.webhooks.Rejected(); rejected > 0 {
		return fmt.Errorf("%d webhooks failed the signature check", rejected)
	}
	log.Info("pilot ids", "run", r.runID, "publisher", r.publisherID, "app", r.appID, "campaign", r.campaignID, "engagement", r.engagementID, "redemption", r.redemptionID)
	return nil
}
