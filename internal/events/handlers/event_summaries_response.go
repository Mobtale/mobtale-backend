package handlers

import "github.com/Mobtale/mobtale-backend/internal/events/models"

type eventSummaryRow struct {
	Day         string `json:"day"`
	PublisherID string `json:"publisherId"`
	AppID       string `json:"appId"`
	Environment string `json:"environment"`
	CampaignID  string `json:"campaignId,omitempty"`
	Name        string `json:"name"`
	Events      int64  `json:"events"`
	Users       int64  `json:"users"`
	Sessions    int64  `json:"sessions"`
}

type eventSummariesResponse struct {
	From string            `json:"from"`
	To   string            `json:"to"`
	Rows []eventSummaryRow `json:"rows"`
}

func newEventSummariesResponse(f models.SummaryFilter, summaries []models.DailySummary) eventSummariesResponse {
	rows := make([]eventSummaryRow, 0, len(summaries))
	for _, s := range summaries {
		rows = append(rows, eventSummaryRow{
			Day: s.Day.Format(summaryDateLayout), PublisherID: s.PublisherID, AppID: s.AppID, Environment: s.Environment,
			CampaignID: s.CampaignID, Name: s.Name, Events: s.Events, Users: s.Users, Sessions: s.Sessions,
		})
	}
	return eventSummariesResponse{From: f.From.Format(summaryDateLayout), To: f.To.Format(summaryDateLayout), Rows: rows}
}
