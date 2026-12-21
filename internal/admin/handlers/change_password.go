package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// ChangePassword is POST /v1/dashboard/me/password. Other sessions end.
func (d *Dashboard) ChangePassword(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFrom(r.Context())
	var req struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	if err := d.admin.ChangePassword(r.Context(), actor, httpx.BearerToken(r), req.CurrentPassword, req.NewPassword, time.Now()); err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"changed": true})
}
