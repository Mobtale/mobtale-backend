package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const findCampaignSQL = campaignSelect + `
	WHERE c.id = $1
	GROUP BY c.id`

// Money that lives in the ledger is left at zero.
func FindCampaign(ctx context.Context, q Querier, id string) (models.Campaign, error) {
	c, err := scanCampaign(q.QueryRow(ctx, findCampaignSQL, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Campaign{}, models.ErrCampaignNotFound
	}
	return c, err
}
