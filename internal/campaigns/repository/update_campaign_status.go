package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const updateCampaignStatusSQL = `
	UPDATE campaigns
	SET status      = $2,
	    updated_at  = now(),
	    approved_at = CASE WHEN $2 = $3 THEN COALESCE(approved_at, now()) ELSE approved_at END,
	    ended_at    = CASE WHEN $2 = $4 THEN now() ELSE ended_at END
	WHERE id = $1`

func UpdateCampaignStatus(ctx context.Context, q Querier, id, status string) error {
	_, err := q.Exec(ctx, updateCampaignStatusSQL, id, status, models.StatusActive, models.StatusEnded)
	return err
}
