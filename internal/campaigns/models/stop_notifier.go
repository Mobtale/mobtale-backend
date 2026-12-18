package models

import (
	"context"

	"github.com/jackc/pgx/v5"
)

// StopNotifier tells publishers that a campaign they were showing has
// stopped. It writes in tx, so the notice exists only if the status change
// commits. Webhooks provide it; it is nil when webhooks are off.
type StopNotifier interface {
	CampaignStopped(ctx context.Context, tx pgx.Tx, s StoppedCampaign) error
}
