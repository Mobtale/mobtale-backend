package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// SignIn is POST /v1/auth/sign-in: an email and password for a session token.
func (d *Dashboard) SignIn(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	session, err := d.admin.SignIn(r.Context(), req.Email, req.Password, time.Now())
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	writeSecret(w, http.StatusOK, newSessionResponse(session))
}
