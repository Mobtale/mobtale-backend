package rules

import "github.com/Mobtale/mobtale-backend/internal/decisioning/models"

// FitsBudget says whether the campaign can still pay for one more engagement
// once open deliveries' holds are set aside, both from its whole budget and
// from what is left of today's daily budget.
func FitsBudget(c models.Candidate, heldPaise int64) bool {
	if c.BudgetPaise-heldPaise < c.PricePaise {
		return false
	}
	return c.DailyBudgetPaise == nil || c.SpentTodayPaise+heldPaise+c.PricePaise <= *c.DailyBudgetPaise
}
