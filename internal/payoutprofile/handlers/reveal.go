package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Reveal is POST /v1/admin/publishers/{publisherId}/payout-profile/reveal: a
// POST, so the audit log records who saw the numbers, and never cached.
func (a *Admin) Reveal(w http.ResponseWriter, r *http.Request) {
	profile, err := a.profiles.Reveal(r.Context(), r.PathValue("publisherId"))
	if err != nil {
		writeProfileError(w, r, a.log, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, newRevealedResponse(profile))
}
