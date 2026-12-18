package handlers

import "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"

type placementResponse struct {
	PlacementID string   `json:"placementId"`
	Name        string   `json:"name,omitempty"`
	GigTypes    []string `json:"gigTypes"`
}

func newPlacementResponse(p models.Placement) placementResponse {
	gigTypes := p.GigTypes
	if gigTypes == nil {
		gigTypes = []string{}
	}
	return placementResponse{PlacementID: p.ID, Name: p.Name, GigTypes: gigTypes}
}
