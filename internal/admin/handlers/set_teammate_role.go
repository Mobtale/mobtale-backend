package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// SetTeammateRole is PUT /v1/dashboard/team/{userId}/role, for owners.
func (d *Dashboard) SetTeammateRole(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFrom(r.Context())
	var req struct {
		TeamRole string `json:"teamRole"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	u, err := d.admin.SetTeammateRole(r.Context(), actor, r.PathValue("userId"), req.TeamRole)
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newDashboardUserResponse(u))
}
