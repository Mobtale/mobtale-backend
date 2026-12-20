package handlers

import "github.com/Mobtale/mobtale-backend/internal/events/models"

type performanceResponse struct {
	From   string                `json:"from"`
	To     string                `json:"to"`
	Totals performanceCountsBody `json:"totals"`
	Rows   []performanceRowBody  `json:"rows"`
}

func newPerformanceResponse(report models.PerformanceReport) performanceResponse {
	rows := make([]performanceRowBody, 0, len(report.Rows))
	for _, p := range report.Rows {
		rows = append(rows, performanceRowBody{
			Day: p.Day.Format(summaryDateLayout), PublisherID: p.PublisherID, AppID: p.AppID, AppName: p.AppName, Environment: p.Environment,
			CampaignID: p.CampaignID, CampaignName: p.CampaignName, performanceCountsBody: newPerformanceCountsBody(p.Counts, report.ShowMoney),
		})
	}
	return performanceResponse{
		From: report.Filter.From.Format(summaryDateLayout), To: report.Filter.To.Format(summaryDateLayout),
		Totals: newPerformanceCountsBody(report.Totals, report.ShowMoney), Rows: rows,
	}
}
