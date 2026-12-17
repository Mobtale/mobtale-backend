package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// LockCampaignBudget holds the campaign's budget lock until the transaction
// ends. Take several in campaign id order so two transactions cannot
// deadlock.
func LockCampaignBudget(ctx context.Context, q Querier, campaignID string) error {
	_, err := q.Exec(ctx, advisoryLockSQL, models.BudgetLockKeyPrefix+campaignID)
	return err
}
