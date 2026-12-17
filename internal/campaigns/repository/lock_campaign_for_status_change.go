package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const lockCampaignForStatusChangeSQL = `
	SELECT status, price_paise, budget_account_id
	FROM campaigns
	WHERE id = $1
	FOR UPDATE`

// Locks the row so two status changes on one campaign run one after the other.
func LockCampaignForStatusChange(ctx context.Context, tx pgx.Tx, id string) (status string, pricePaise, budgetAccountID int64, err error) {
	err = tx.QueryRow(ctx, lockCampaignForStatusChangeSQL, id).Scan(&status, &pricePaise, &budgetAccountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", 0, 0, models.ErrCampaignNotFound
	}
	return status, pricePaise, budgetAccountID, err
}
