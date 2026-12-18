package handlers

import "github.com/Mobtale/mobtale-backend/internal/admin/models"

type issuedDashboardUserResponse struct {
	User  dashboardUserResponse `json:"user"`
	Token string                `json:"token"`
}

func newIssuedDashboardUserResponse(i models.IssuedDashboardUser) issuedDashboardUserResponse {
	return issuedDashboardUserResponse{User: newDashboardUserResponse(i.User), Token: i.Token}
}
