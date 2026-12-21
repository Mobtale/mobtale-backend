package handlers

import "github.com/Mobtale/mobtale-backend/internal/tenancy/models"

type appWithPlacementsResponse struct {
	appResponse
	Placements []placementResponse `json:"placements"`
}

func newAppWithPlacementsResponse(a models.AppWithPlacements) appWithPlacementsResponse {
	return appWithPlacementsResponse{appResponse: newAppResponse(a.App), Placements: mapEach(a.Placements, newPlacementResponse)}
}
