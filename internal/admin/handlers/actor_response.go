package handlers

import "github.com/Mobtale/mobtale-backend/internal/admin/models"

type actorResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	BrandID     string `json:"brandId,omitempty"`
	PublisherID string `json:"publisherId,omitempty"`
	TeamRole    string `json:"teamRole"`
}

func newActorResponse(a models.Actor) actorResponse {
	return actorResponse{ID: a.ID, Name: a.Name, Role: a.Role, BrandID: a.BrandID, PublisherID: a.PublisherID, TeamRole: a.TeamRole}
}
