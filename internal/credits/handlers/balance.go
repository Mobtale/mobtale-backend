package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Balance is GET /v1/credits/balance.
func (h *Wallets) Balance(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "SESSION_EXPIRED", "session token or API secret is missing, unknown or expired", false)
		return
	}
	balance, err := h.credits.Balance(r.Context(), userID, time.Now())
	if err != nil {
		writeCreditsError(w, r, h.log, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, newBalanceResponse(balance, h.credits.Settings()))
}
