package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// ClearEmergencyStop is POST /v1/admin/emergency-stop/clear. Clearing with no
// active stop changes nothing.
func (d *Dashboard) ClearEmergencyStop(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFrom(r.Context())
	state, err := d.admin.ClearEmergencyStop(r.Context(), actor.ID, time.Now())
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newEmergencyStopStateResponse(state))
}
