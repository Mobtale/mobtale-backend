package handlers

import "github.com/Mobtale/mobtale-backend/internal/events/models"

type earningsResponse struct {
	From   string             `json:"from"`
	To     string             `json:"to"`
	Totals earningsCountsBody `json:"totals"`
	Rows   []earningsRowBody  `json:"rows"`
}

func newEarningsResponse(report models.EarningsReport) earningsResponse {
	rows := make([]earningsRowBody, 0, len(report.Rows))
	for _, e := range report.Rows {
		rows = append(rows, earningsRowBody{
			Day: e.Day.Format(summaryDateLayout), AppID: e.AppID, AppName: e.AppName, PlacementID: e.PlacementID,
			PlacementName: e.PlacementName, Environment: e.Environment, CampaignID: e.CampaignID,
			CampaignName: e.CampaignName, BrandName: e.BrandName, earningsCountsBody: newEarningsCountsBody(e.Counts),
		})
	}
	return earningsResponse{
		From: report.Filter.From.Format(summaryDateLayout), To: report.Filter.To.Format(summaryDateLayout),
		Totals: newEarningsCountsBody(report.Totals), Rows: rows,
	}
}
