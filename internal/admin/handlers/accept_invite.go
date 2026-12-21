package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// AcceptInvite is POST /v1/auth/accept-invite: an email, invite code and new
// password for a session token.
func (d *Dashboard) AcceptInvite(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email      string `json:"email"`
		InviteCode string `json:"inviteCode"`
		Password   string `json:"password"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	session, err := d.admin.AcceptInvite(r.Context(), req.Email, req.InviteCode, req.Password, time.Now())
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	writeSecret(w, http.StatusOK, newSessionResponse(session))
}
