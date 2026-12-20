package app

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
)

// CampaignHeldBudget lets campaigns ask decisioning how much budget is still
// promised to users mid-gig, so neither module imports the other.
type CampaignHeldBudget struct{}

func (CampaignHeldBudget) HeldPaiseInTx(ctx context.Context, tx pgx.Tx, campaignID string) (int64, error) {
	return decisioningservices.LockAndSumHeldBudget(ctx, tx, campaignID, time.Now())
}
