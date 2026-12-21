package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

type placementResponse struct {
	PlacementID string     `json:"placementId"`
	AppID       string     `json:"appId"`
	Name        string     `json:"name"`
	GigTypes    []string   `json:"gigTypes"`
	CreatedAt   time.Time  `json:"createdAt"`
	PausedAt    *time.Time `json:"pausedAt,omitempty"`
}

func newPlacementResponse(p models.Placement) placementResponse {
	return placementResponse{PlacementID: p.ID, AppID: p.AppID, Name: p.Name, GigTypes: p.GigTypes, CreatedAt: p.CreatedAt, PausedAt: p.PausedAt}
}
