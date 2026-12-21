package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// CloseTicket is POST /v1/dashboard/support-tickets/{ticketId}/close.
func (d *Dashboard) CloseTicket(w http.ResponseWriter, r *http.Request) {
	caller, ok := d.callerFrom(r.Context())
	if !ok {
		writeNoCaller(w, r)
		return
	}
	closed, err := d.support.CloseTicket(r.Context(), caller, r.PathValue("ticketId"), time.Now())
	if err != nil {
		writeSupportError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newTicketResponse(closed))
}
