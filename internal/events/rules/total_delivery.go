package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

func TotalDelivery(rows []models.DailyDelivery) models.DeliveryCounts {
	var total models.DeliveryCounts
	for _, row := range rows {
		total.Requests += row.Counts.Requests
		total.Filled += row.Counts.Filled
		total.NoGigs += row.Counts.NoGigs
		total.DailyCapReached += row.Counts.DailyCapReached
		total.Paused += row.Counts.Paused
		total.Served += row.Counts.Served
	}
	return total
}
