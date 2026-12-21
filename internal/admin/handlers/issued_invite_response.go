package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

type issuedInviteResponse struct {
	User       dashboardUserResponse `json:"user"`
	InviteCode string                `json:"inviteCode"`
	ExpiresAt  time.Time             `json:"expiresAt"`
}

func newIssuedInviteResponse(i models.IssuedInvite) issuedInviteResponse {
	return issuedInviteResponse{User: newDashboardUserResponse(i.User), InviteCode: i.Code, ExpiresAt: i.ExpiresAt}
}
