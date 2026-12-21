package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Ticket is GET /v1/dashboard/support-tickets/{ticketId}: the ticket with its messages.
func (d *Dashboard) Ticket(w http.ResponseWriter, r *http.Request) {
	caller, ok := d.callerFrom(r.Context())
	if !ok {
		writeNoCaller(w, r)
		return
	}
	conversation, err := d.support.Conversation(r.Context(), caller, r.PathValue("ticketId"))
	if err != nil {
		writeSupportError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newConversationResponse(conversation))
}
