package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

func addEarnings(total *models.EarningsCounts, c models.EarningsCounts) {
	total.Verified += c.Verified
	total.Reversed += c.Reversed
	total.EarnedPaise += c.EarnedPaise
	total.ReversedPaise += c.ReversedPaise
}
