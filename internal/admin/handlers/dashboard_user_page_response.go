package handlers

import "github.com/Mobtale/mobtale-backend/internal/admin/models"

type dashboardUserPageResponse struct {
	Items     []dashboardUserResponse `json:"items"`
	NextAfter string                  `json:"nextAfter,omitempty"`
}

func newDashboardUserPageResponse(p models.DashboardUserPage) dashboardUserPageResponse {
	items := make([]dashboardUserResponse, 0, len(p.Users))
	for _, u := range p.Users {
		items = append(items, newDashboardUserResponse(u))
	}
	return dashboardUserPageResponse{Items: items, NextAfter: p.NextAfter}
}
