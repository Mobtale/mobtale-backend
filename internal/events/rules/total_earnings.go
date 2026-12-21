package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

func TotalEarnings(rows []models.DailyEarnings) models.EarningsCounts {
	var total models.EarningsCounts
	for _, row := range rows {
		addEarnings(&total, row.Counts)
	}
	return total
}
