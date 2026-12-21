package handlers

import "github.com/Mobtale/mobtale-backend/internal/campaigns/models"

type publisherCampaignPageResponse struct {
	Items      []publisherCampaignResponse `json:"items"`
	NextCursor string                      `json:"nextCursor,omitempty"`
}

func newPublisherCampaignPageResponse(page models.PublisherCampaignPage) publisherCampaignPageResponse {
	items := make([]publisherCampaignResponse, 0, len(page.Items))
	for _, c := range page.Items {
		items = append(items, newPublisherCampaignResponse(c))
	}
	return publisherCampaignPageResponse{Items: items, NextCursor: page.NextCursor}
}
