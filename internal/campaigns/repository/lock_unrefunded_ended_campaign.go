package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const lockUnrefundedEndedCampaignSQL = `
	SELECT id, brand_id, status, price_paise, budget_account_id
	FROM campaigns
	WHERE id = $1 AND status = 'ended' AND refunded_at IS NULL
	FOR UPDATE`

// Locks an ended campaign that still holds budget back, so two workers never
// refund it at once. found is false once it has been refunded. Only the
// fields a refund needs are filled in.
func LockUnrefundedEndedCampaign(ctx context.Context, tx pgx.Tx, id string) (c models.Campaign, found bool, err error) {
	err = tx.QueryRow(ctx, lockUnrefundedEndedCampaignSQL, id).Scan(&c.ID, &c.BrandID, &c.Status, &c.PricePaise, &c.BudgetAccountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Campaign{}, false, nil
	}
	return c, err == nil, err
}
