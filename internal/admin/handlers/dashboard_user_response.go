package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

type dashboardUserResponse struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Role        string     `json:"role"`
	BrandID     string     `json:"brandId,omitempty"`
	PublisherID string     `json:"publisherId,omitempty"`
	TokenPrefix string     `json:"tokenPrefix"`
	Email       string     `json:"email,omitempty"`
	TeamRole    string     `json:"teamRole"`
	Invited     bool       `json:"invited"`
	CreatedAt   time.Time  `json:"createdAt"`
	DisabledAt  *time.Time `json:"disabledAt,omitempty"`
}

func newDashboardUserResponse(u models.DashboardUser) dashboardUserResponse {
	return dashboardUserResponse{
		ID: u.ID, Name: u.Name, Role: u.Role, BrandID: u.BrandID, PublisherID: u.PublisherID,
		TokenPrefix: u.TokenPrefix, Email: u.Email, TeamRole: u.TeamRole, Invited: u.Invited,
		CreatedAt: u.CreatedAt, DisabledAt: u.DisabledAt,
	}
}
