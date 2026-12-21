package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

func TotalPerformance(rows []models.DailyPerformance) models.PerformanceCounts {
	var total models.PerformanceCounts
	for _, row := range rows {
		total.Served += row.Counts.Served
		total.Impressions += row.Counts.Impressions
		total.Starts += row.Counts.Starts
		total.Verified += row.Counts.Verified
		total.Reversed += row.Counts.Reversed
		total.Rejected += row.Counts.Rejected
		total.SpentPaise += row.Counts.SpentPaise
	}
	return total
}
