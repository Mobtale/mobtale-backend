package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Start is POST /v1/engagement-sessions: 201 for a new engagement, 200 when
// the delivery was started before.
func (h *Engagements) Start(w http.ResponseWriter, r *http.Request) {
	requester, ok := h.requesterFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "SESSION_EXPIRED", "session token is missing, unknown or expired", true)
		return
	}
	var req struct {
		DeliveryID string `json:"deliveryId"`
	}
	if err := httpx.DecodeJSON(w, r, h.maxBodyBytes, &req); err != nil {
		writeVerificationError(w, r, h.log, err)
		return
	}
	started, err := h.verification.StartEngagement(r.Context(), req.DeliveryID, requester, time.Now())
	if err != nil {
		writeVerificationError(w, r, h.log, err)
		return
	}
	status := http.StatusOK
	if started.Created {
		status = http.StatusCreated
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, status, newEngagementSessionResponse(started))
}
