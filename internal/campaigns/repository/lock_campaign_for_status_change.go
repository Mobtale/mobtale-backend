package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const lockCampaignForStatusChangeSQL = `
	SELECT id, brand_id, status, price_paise, budget_account_id
	FROM campaigns
	WHERE id = $1
	FOR UPDATE`

// Locks the row so two status changes on one campaign run one after the
// other, and so an end waits for funds already under way. Only the fields a
// status change needs are filled in.
func LockCampaignForStatusChange(ctx context.Context, tx pgx.Tx, id string) (models.Campaign, error) {
	var c models.Campaign
	err := tx.QueryRow(ctx, lockCampaignForStatusChangeSQL, id).Scan(&c.ID, &c.BrandID, &c.Status, &c.PricePaise, &c.BudgetAccountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Campaign{}, models.ErrCampaignNotFound
	}
	return c, err
}
