package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

// fillMoney adds what lives in the ledger: the budget left and what was spent
// today (refunds are not spending), then whether the campaign can serve now.
func (s *Campaigns) fillMoney(ctx context.Context, c *models.Campaign, now time.Time) error {
	budget, err := s.ledger.Balance(ctx, c.BudgetAccountID)
	if err != nil {
		return fmt.Errorf("read campaign budget: %w", err)
	}
	spentToday, err := s.ledger.DebitedSince(ctx, c.BudgetAccountID, rules.StartOfDay(now, s.settings.DayLocation), models.LedgerKindRefundCampaign)
	if err != nil {
		return fmt.Errorf("read today's spend: %w", err)
	}
	c.BudgetPaise = budget
	c.SpentTodayPaise = spentToday
	c.ServingNow = rules.CanServe(*c, now)
	return nil
}
