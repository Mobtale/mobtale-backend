package pilot

import (
	"context"

	webhookmodels "github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// AwaitMoneyWebhooks waits for the signed webhooks a partner backend acts
// on: the engagement, the credits it issued and the redemption.
func (r *Run) AwaitMoneyWebhooks(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, r.settings.WaitTimeout)
	defer cancel()
	forEngagement := func(e ReceivedWebhook) bool { return e.Data["engagementId"] == r.engagementID }
	forRedemption := func(e ReceivedWebhook) bool { return e.Data["redemptionId"] == r.redemptionID }

	if _, err := r.webhooks.WaitFor(ctx, webhookmodels.EventEngagementVerified, forEngagement); err != nil {
		return err
	}
	if _, err := r.webhooks.WaitFor(ctx, webhookmodels.EventCreditsIssued, forEngagement); err != nil {
		return err
	}
	_, err := r.webhooks.WaitFor(ctx, webhookmodels.EventCreditsRedeemed, forRedemption)
	return err
}
