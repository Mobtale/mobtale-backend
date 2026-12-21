package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// PublisherProfile is GET /v1/admin/publishers/{publisherId}/payout-profile.
func (a *Admin) PublisherProfile(w http.ResponseWriter, r *http.Request) {
	masked, err := a.profiles.Masked(r.Context(), r.PathValue("publisherId"))
	if err != nil {
		writeProfileError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newMaskedResponse(masked))
}
