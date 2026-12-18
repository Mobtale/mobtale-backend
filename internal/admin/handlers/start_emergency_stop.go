package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// StartEmergencyStop is POST /v1/admin/emergency-stop: 201 when this call
// stopped delivery, 200 when a stop was already active.
func (d *Dashboard) StartEmergencyStop(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	actor, _ := ActorFrom(r.Context())
	stop, started, err := d.admin.StartEmergencyStop(r.Context(), actor.ID, req.Reason, time.Now())
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	status := http.StatusOK
	if started {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, newEmergencyStopStateResponse(models.EmergencyStopState{Active: true, Latest: &stop}))
}
