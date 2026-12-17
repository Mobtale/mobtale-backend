package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

// CanServe says whether the campaign may be shown now: it is active, inside
// its schedule, and both its budget and what is left of today's budget cover
// one engagement. BudgetPaise and SpentTodayPaise must be filled in.
func CanServe(c models.Campaign, now time.Time) bool {
	if c.Status != models.StatusActive || now.Before(c.StartsAt) {
		return false
	}
	if c.EndsAt != nil && !now.Before(*c.EndsAt) {
		return false
	}
	if c.BudgetPaise < c.PricePaise {
		return false
	}
	return c.DailyBudgetPaise == nil || *c.DailyBudgetPaise-c.SpentTodayPaise >= c.PricePaise
}
