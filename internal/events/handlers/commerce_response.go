package handlers

import "github.com/Mobtale/mobtale-backend/internal/events/models"

type commerceDayBody struct {
	Day string `json:"day"`
	commerceCountsBody
}

type commerceResponse struct {
	From   string             `json:"from"`
	To     string             `json:"to"`
	Totals commerceCountsBody `json:"totals"`
	Days   []commerceDayBody  `json:"days"`
}

func newCommerceResponse(report models.CommerceReport) commerceResponse {
	days := make([]commerceDayBody, 0, len(report.Days))
	for _, d := range report.Days {
		days = append(days, commerceDayBody{Day: d.Day.Format(summaryDateLayout), commerceCountsBody: newCommerceCountsBody(d.Counts)})
	}
	return commerceResponse{
		From: report.Filter.From.Format(summaryDateLayout), To: report.Filter.To.Format(summaryDateLayout),
		Totals: newCommerceCountsBody(report.Totals), Days: days,
	}
}
