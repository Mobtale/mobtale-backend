package handlers

import "github.com/Mobtale/mobtale-backend/internal/webhooks/models"

type endpointListResponse struct {
	Items []endpointResponse `json:"items"`
}

func newEndpointListResponse(endpoints []models.Endpoint) endpointListResponse {
	items := make([]endpointResponse, 0, len(endpoints))
	for _, e := range endpoints {
		items = append(items, newEndpointResponse(e))
	}
	return endpointListResponse{Items: items}
}
