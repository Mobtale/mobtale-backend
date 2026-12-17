package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const lockCampaignForFundingSQL = `
	SELECT status, budget_account_id
	FROM campaigns
	WHERE id = $1
	FOR SHARE`

// A shared lock lets funds run side by side but makes an end wait for them,
// so no money lands in a budget after it was refunded.
func LockCampaignForFunding(ctx context.Context, tx pgx.Tx, id string) (status string, budgetAccountID int64, err error) {
	err = tx.QueryRow(ctx, lockCampaignForFundingSQL, id).Scan(&status, &budgetAccountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, models.ErrCampaignNotFound
	}
	return status, budgetAccountID, err
}
