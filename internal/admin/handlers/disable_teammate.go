package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// DisableTeammate is POST /v1/dashboard/team/{userId}/disable, for owners.
func (d *Dashboard) DisableTeammate(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFrom(r.Context())
	u, err := d.admin.DisableTeammate(r.Context(), actor, r.PathValue("userId"), time.Now())
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newDashboardUserResponse(u))
}
