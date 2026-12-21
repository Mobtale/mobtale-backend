package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// SignOut is POST /v1/auth/sign-out: the bearer session ends at once.
// Signing out twice, or with another kind of token, still succeeds.
func (d *Dashboard) SignOut(w http.ResponseWriter, r *http.Request) {
	if err := d.admin.SignOut(r.Context(), httpx.BearerToken(r)); err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"signedOut": true})
}
