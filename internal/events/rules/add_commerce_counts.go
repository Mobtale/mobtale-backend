package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

func AddCommerceCounts(days []models.DayCommerce) models.CommerceCounts {
	var total models.CommerceCounts
	for _, d := range days {
		total.Confirmed += d.Counts.Confirmed
		total.OrdersWithTotal += d.Counts.OrdersWithTotal
		total.OrderTotalPaise += d.Counts.OrderTotalPaise
		total.RedeemedPaise += d.Counts.RedeemedPaise
		total.RedeemedOnTotalledPaise += d.Counts.RedeemedOnTotalledPaise
	}
	return total
}
