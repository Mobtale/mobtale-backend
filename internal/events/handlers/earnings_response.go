package handlers

import (
	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

const impressionsPerThousand = 1000

type earningsDayBody struct {
	Day string `json:"day"`
	earningsCountsBody
}

type earningsPlacementBody struct {
	AppID         string `json:"appId"`
	AppName       string `json:"appName"`
	PlacementID   string `json:"placementId"`
	PlacementName string `json:"placementName"`
	earningsCountsBody
}

type earningsResponse struct {
	From        string             `json:"from"`
	To          string             `json:"to"`
	Totals      earningsCountsBody `json:"totals"`
	Impressions int64              `json:"impressions"`
	// Absent when no impression was counted.
	EarnedPerThousandImpressionsPaise *int64                  `json:"earnedPerThousandImpressionsPaise,omitempty"`
	Days                              []earningsDayBody       `json:"days"`
	Placements                        []earningsPlacementBody `json:"placements"`
	Rows                              []earningsRowBody       `json:"rows"`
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
	days := make([]earningsDayBody, 0, len(report.Days))
	for _, d := range report.Days {
		days = append(days, earningsDayBody{Day: d.Day.Format(summaryDateLayout), earningsCountsBody: newEarningsCountsBody(d.Counts)})
	}
	placements := make([]earningsPlacementBody, 0, len(report.Placements))
	for _, p := range report.Placements {
		placements = append(placements, earningsPlacementBody{
			AppID: p.AppID, AppName: p.AppName, PlacementID: p.PlacementID, PlacementName: p.PlacementName, earningsCountsBody: newEarningsCountsBody(p.Counts),
		})
	}
	response := earningsResponse{
		From: report.Filter.From.Format(summaryDateLayout), To: report.Filter.To.Format(summaryDateLayout),
		Totals: newEarningsCountsBody(report.Totals), Impressions: report.Impressions, Days: days, Placements: placements, Rows: rows,
	}
	if perThousand, ok := rules.PerUnitPaise(report.Totals.EarnedPaise, report.Impressions, impressionsPerThousand); ok {
		response.EarnedPerThousandImpressionsPaise = &perThousand
	}
	return response
}
