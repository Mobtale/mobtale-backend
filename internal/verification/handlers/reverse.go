package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Reverse is POST /v1/admin/engagements/{engagementId}/reverse.
func (h *Admin) Reverse(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Reason string `json:"reason"`
	}
	if err := httpx.DecodeJSON(w, r, h.maxBodyBytes, &req); err != nil {
		writeVerificationError(w, r, h.log, err)
		return
	}
	reversed, err := h.verification.ReverseEngagement(r.Context(), r.PathValue("engagementId"), req.Reason, time.Now())
	if err != nil {
		writeVerificationError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newReversalResponse(reversed))
}
