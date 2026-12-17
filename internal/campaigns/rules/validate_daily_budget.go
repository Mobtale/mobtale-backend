package rules

import "github.com/Mobtale/mobtale-backend/internal/campaigns/models"

// A daily budget is optional; when set it must pay for at least one engagement.
func ValidateDailyBudget(dailyBudgetPaise *int64, pricePaise int64) error {
	if dailyBudgetPaise != nil && *dailyBudgetPaise < pricePaise {
		return models.ErrInvalidDailyBudget
	}
	return nil
}
