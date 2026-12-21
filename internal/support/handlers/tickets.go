package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Tickets is GET /v1/dashboard/support-tickets.
func (d *Dashboard) Tickets(w http.ResponseWriter, r *http.Request) {
	caller, ok := d.callerFrom(r.Context())
	if !ok {
		writeNoCaller(w, r)
		return
	}
	filter, ok := ticketFilterFrom(r)
	if !ok {
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "limit must be a whole number of 1 or more", false)
		return
	}
	page, err := d.support.Tickets(r.Context(), caller, filter)
	if err != nil {
		writeSupportError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newTicketPageResponse(page))
}
