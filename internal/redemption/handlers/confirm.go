package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Confirm is POST /v1/redemptions/{redemptionId}/confirm.
func (h *Redemptions) Confirm(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.callerFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "INVALID_API_SECRET", "API secret is missing, unknown or revoked", false)
		return
	}
	redemption, err := h.redemptions.Confirm(r.Context(), caller, r.PathValue("redemptionId"), time.Now())
	if err != nil {
		writeRedemptionError(w, r, h.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newRedemptionResponse(redemption))
}
