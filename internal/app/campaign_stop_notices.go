package app

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"

	campaignmodels "github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	webhookmodels "github.com/Mobtale/mobtale-backend/internal/webhooks/models"
	webhookservices "github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

// CampaignStopNotices writes campaign.paused for every publisher that was
// showing a campaign that was just paused or ended, to both its sandbox and
// live endpoints, since campaigns serve in both. An environment with no
// endpoint skips the event.
type CampaignStopNotices struct {
	Webhooks *webhookservices.Webhooks
}

// NewCampaignStopNotices is a nil notifier when webhooks are off, so
// campaigns can test it against nil.
func NewCampaignStopNotices(webhooks *webhookservices.Webhooks) campaignmodels.StopNotifier {
	if webhooks == nil {
		return nil
	}
	return CampaignStopNotices{Webhooks: webhooks}
}

func (n CampaignStopNotices) CampaignStopped(ctx context.Context, tx pgx.Tx, s campaignmodels.StoppedCampaign) error {
	publisherIDs := make([]string, 0, len(s.PlacementsByPublisher))
	for publisherID := range s.PlacementsByPublisher {
		publisherIDs = append(publisherIDs, publisherID)
	}
	sort.Strings(publisherIDs)
	at := s.At.UTC().Format(time.RFC3339)
	for _, publisherID := range publisherIDs {
		for _, environment := range []string{webhookmodels.EnvironmentSandbox, webhookmodels.EnvironmentLive} {
			err := n.Webhooks.Enqueue(ctx, tx, webhookmodels.NewEvent{
				PublisherID: publisherID,
				Environment: environment,
				Type:        webhookmodels.EventCampaignPaused,
				// The stop's time tells a later pause of the same campaign
				// from this one.
				DedupeKey: fmt.Sprintf("%s:%s:%s:%s:%d", webhookmodels.EventCampaignPaused, s.CampaignID, publisherID, environment, s.At.UnixMicro()),
				Data: map[string]any{
					"campaignId": s.CampaignID, "brandId": s.BrandID, "status": s.Status,
					"placementIds": s.PlacementsByPublisher[publisherID], "stoppedAt": at,
				},
			}, s.At)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
