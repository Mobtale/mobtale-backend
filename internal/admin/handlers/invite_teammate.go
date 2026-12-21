package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// InviteTeammate is POST /v1/dashboard/team/invites, for owners.
func (d *Dashboard) InviteTeammate(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFrom(r.Context())
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		TeamRole string `json:"teamRole"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	issued, err := d.admin.InviteTeammate(r.Context(), actor, req.Name, req.Email, req.TeamRole, time.Now())
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	writeSecret(w, http.StatusCreated, newIssuedInviteResponse(issued))
}
