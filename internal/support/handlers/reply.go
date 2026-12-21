package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Reply is POST /v1/dashboard/support-tickets/{ticketId}/messages.
func (d *Dashboard) Reply(w http.ResponseWriter, r *http.Request) {
	caller, ok := d.callerFrom(r.Context())
	if !ok {
		writeNoCaller(w, r)
		return
	}
	var req struct {
		Body string `json:"body"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeSupportError(w, r, d.log, err)
		return
	}
	conversation, err := d.support.Reply(r.Context(), caller, r.PathValue("ticketId"), req.Body, time.Now())
	if err != nil {
		writeSupportError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newConversationResponse(conversation))
}
