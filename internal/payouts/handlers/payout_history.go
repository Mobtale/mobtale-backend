package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// PayoutHistory is GET /v1/dashboard/payouts: the payouts recorded to the
// caller's publisher, newest first.
func (d *Dashboard) PayoutHistory(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "only a publisher's dashboard users see its payouts", false)
		return
	}
	req, ok := pageRequestFrom(r)
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "limit must be a whole number of 1 or more", false)
		return
	}
	page, err := d.payouts.ListPayouts(r.Context(), publisherID, req)
	if err != nil {
		writePayoutError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPayoutHistoryResponse(page))
}
