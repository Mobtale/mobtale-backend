package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (h *Batches) Create(w http.ResponseWriter, r *http.Request) {
	requester, ok := h.requesterFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "SESSION_EXPIRED", "session token is missing, unknown or expired", true)
		return
	}
	var req struct {
		Events []eventRequest `json:"events"`
	}
	if err := httpx.DecodeJSON(w, r, h.maxBodyBytes, &req); err != nil {
		writeEventsError(w, r, h.log, err)
		return
	}
	events := make([]models.Event, len(req.Events))
	for i, e := range req.Events {
		events[i] = e.event()
	}
	result, err := h.events.IngestBatch(r.Context(), requester, events)
	if err != nil {
		writeEventsError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusAccepted, newBatchResultResponse(result))
}
