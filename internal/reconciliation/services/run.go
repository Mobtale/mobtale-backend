package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
	"github.com/Mobtale/mobtale-backend/internal/reconciliation/repository"
)

// Run makes every check over the records since Lookback before now and
// returns what disagrees, at most MaxIssuesPerCheck for each check.
func (r *Reconciliation) Run(ctx context.Context, now time.Time) ([]models.Issue, error) {
	since := now.Add(-r.settings.Lookback)
	limit := r.settings.MaxIssuesPerCheck
	checks := []struct {
		name string
		find func() ([]models.Issue, error)
	}{
		{models.CheckUnpaidEngagement, func() ([]models.Issue, error) {
			return repository.FindUnpaidEngagements(ctx, r.pool, since, r.links, limit)
		}},
		{models.CheckPaymentWithoutEngagement, func() ([]models.Issue, error) {
			return repository.FindPaymentsWithoutEngagement(ctx, r.pool, since, r.links, limit)
		}},
		{models.CheckRewardMismatch, func() ([]models.Issue, error) {
			return repository.FindRewardMismatches(ctx, r.pool, since, r.links, r.settings.CreditValuePaise, limit)
		}},
		{models.CheckUnspentRedemption, func() ([]models.Issue, error) {
			return repository.FindUnspentRedemptions(ctx, r.pool, since, r.links, limit)
		}},
		{models.CheckSpendWithoutRedemption, func() ([]models.Issue, error) {
			return repository.FindSpendsWithoutRedemption(ctx, r.pool, since, r.links, limit)
		}},
		{models.CheckSpendMismatch, func() ([]models.Issue, error) {
			return repository.FindSpendMismatches(ctx, r.pool, since, r.links, limit)
		}},
		{models.CheckUnpostedReversal, func() ([]models.Issue, error) {
			return repository.FindUnpostedReversals(ctx, r.pool, since, r.links, limit)
		}},
		{models.CheckReversalWithoutEngagement, func() ([]models.Issue, error) {
			return repository.FindReversalsWithoutEngagement(ctx, r.pool, since, r.links, limit)
		}},
	}
	var issues []models.Issue
	for _, c := range checks {
		found, err := c.find()
		if err != nil {
			return issues, fmt.Errorf("%s: %w", c.name, err)
		}
		issues = append(issues, found...)
	}
	return issues, nil
}
