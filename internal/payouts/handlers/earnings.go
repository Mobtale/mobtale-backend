package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Earnings is GET /v1/dashboard/earnings: what Mobtale owes the caller's
// publisher now and has paid it so far.
func (d *Dashboard) Earnings(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "only a publisher's dashboard users see its earnings", false)
		return
	}
	owed, err := d.payouts.Payable(r.Context(), publisherID)
	if err != nil {
		writePayoutError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPayableResponse(owed))
}
