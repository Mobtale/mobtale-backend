package handlers

import "github.com/Mobtale/mobtale-backend/internal/events/models"

type deliveryResponse struct {
	From   string             `json:"from"`
	To     string             `json:"to"`
	Totals deliveryCountsBody `json:"totals"`
	Rows   []deliveryRowBody  `json:"rows"`
}

func newDeliveryResponse(report models.DeliveryReport) deliveryResponse {
	rows := make([]deliveryRowBody, 0, len(report.Rows))
	for _, d := range report.Rows {
		rows = append(rows, deliveryRowBody{
			Day: d.Day.Format(summaryDateLayout), AppID: d.AppID, AppName: d.AppName, PlacementID: d.PlacementID,
			PlacementName: d.PlacementName, Environment: d.Environment, deliveryCountsBody: newDeliveryCountsBody(d.Counts),
		})
	}
	return deliveryResponse{
		From: report.Filter.From.Format(summaryDateLayout), To: report.Filter.To.Format(summaryDateLayout),
		Totals: newDeliveryCountsBody(report.Totals), Rows: rows,
	}
}
