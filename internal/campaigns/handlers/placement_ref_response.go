package handlers

import "github.com/Mobtale/mobtale-backend/internal/campaigns/models"

type placementRefResponse struct {
	PlacementID string `json:"placementId"`
	Name        string `json:"name"`
	AppID       string `json:"appId"`
	AppName     string `json:"appName"`
}

func newPlacementRefResponse(p models.PlacementRef) placementRefResponse {
	return placementRefResponse{PlacementID: p.ID, Name: p.Name, AppID: p.AppID, AppName: p.AppName}
}
