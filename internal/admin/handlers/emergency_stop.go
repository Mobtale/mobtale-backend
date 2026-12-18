package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// EmergencyStop is GET /v1/admin/emergency-stop.
func (d *Dashboard) EmergencyStop(w http.ResponseWriter, r *http.Request) {
	state, err := d.admin.EmergencyStopState(r.Context())
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newEmergencyStopStateResponse(state))
}
