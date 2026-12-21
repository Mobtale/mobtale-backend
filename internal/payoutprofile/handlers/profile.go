package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Profile is GET /v1/dashboard/payout-profile.
func (d *Dashboard) Profile(w http.ResponseWriter, r *http.Request) {
	editor, ok := d.editorFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	masked, err := d.profiles.Masked(r.Context(), editor.PublisherID)
	if err != nil {
		writeProfileError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newMaskedResponse(masked))
}
