package handlers

import "github.com/Mobtale/mobtale-backend/internal/campaigns/models"

type campaignPageResponse struct {
	Items      []campaignResponse `json:"items"`
	NextCursor string             `json:"nextCursor,omitempty"`
}

func newCampaignPageResponse(page models.CampaignPage) campaignPageResponse {
	items := make([]campaignResponse, 0, len(page.Items))
	for _, c := range page.Items {
		items = append(items, newCampaignResponse(c))
	}
	return campaignPageResponse{Items: items, NextCursor: page.NextCursor}
}
