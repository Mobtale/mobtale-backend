package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

// OpenTicket is POST /v1/dashboard/support-tickets.
func (d *Dashboard) OpenTicket(w http.ResponseWriter, r *http.Request) {
	caller, ok := d.callerFrom(r.Context())
	if !ok {
		writeNoCaller(w, r)
		return
	}
	var req struct {
		Subject string `json:"subject"`
		Topic   string `json:"topic"`
		Body    string `json:"body"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeSupportError(w, r, d.log, err)
		return
	}
	opened, err := d.support.OpenTicket(r.Context(), caller, models.NewTicket{Subject: req.Subject, Topic: req.Topic, Body: req.Body}, time.Now())
	if err != nil {
		writeSupportError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newConversationResponse(opened))
}
