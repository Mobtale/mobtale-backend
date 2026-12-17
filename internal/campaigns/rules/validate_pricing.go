package rules

import "github.com/Mobtale/mobtale-backend/internal/campaigns/models"

// The user's reward must be worth less than the price, so every engagement
// leaves a share for the publisher and Mobtale. Compared by division so a
// huge reward cannot overflow int64.
func ValidatePricing(pricePaise, rewardCredits, creditValuePaise int64) error {
	if pricePaise <= 0 || rewardCredits <= 0 || creditValuePaise <= 0 {
		return models.ErrInvalidPricing
	}
	smallestRewardAtOrAbovePrice := (pricePaise + creditValuePaise - 1) / creditValuePaise
	if rewardCredits >= smallestRewardAtOrAbovePrice {
		return models.ErrInvalidPricing
	}
	return nil
}
