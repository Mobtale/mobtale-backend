package app

import (
	"context"

	"github.com/jackc/pgx/v5"

	campaignmodels "github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

// CampaignStopFanout tells every notifier in turn, inside the stop's own transaction.
type CampaignStopFanout []campaignmodels.StopNotifier

func (f CampaignStopFanout) CampaignStopped(ctx context.Context, tx pgx.Tx, s campaignmodels.StoppedCampaign) error {
	for _, n := range f {
		if err := n.CampaignStopped(ctx, tx, s); err != nil {
			return err
		}
	}
	return nil
}
