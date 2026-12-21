package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

func TotalEarnings(rows []models.DailyEarnings) models.EarningsCounts {
	var total models.EarningsCounts
	for _, row := range rows {
		total.Verified += row.Counts.Verified
		total.Reversed += row.Counts.Reversed
		total.EarnedPaise += row.Counts.EarnedPaise
		total.ReversedPaise += row.Counts.ReversedPaise
	}
	return total
}
