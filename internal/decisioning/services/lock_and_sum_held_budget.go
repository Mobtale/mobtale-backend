package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/repository"
)

// LockAndSumHeldBudget takes the campaign's budget lock until tx ends and
// returns what the campaign still owes users who may complete a gig: the
// prices of its open live deliveries, started or not. Holding the lock means
// no completion can spend the budget, and no offer can hold more of it, until
// the caller is done.
func LockAndSumHeldBudget(ctx context.Context, tx pgx.Tx, campaignID string, now time.Time) (int64, error) {
	if err := repository.LockCampaignBudget(ctx, tx, campaignID); err != nil {
		return 0, fmt.Errorf("lock campaign budget: %w", err)
	}
	held, err := repository.HeldPaiseByCampaign(ctx, tx, []string{campaignID}, now)
	if err != nil {
		return 0, fmt.Errorf("sum held budget: %w", err)
	}
	return held[campaignID], nil
}
