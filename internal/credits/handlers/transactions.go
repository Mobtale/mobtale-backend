package handlers

import (
	"net/http"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Transactions is GET /v1/credits/transactions.
func (h *Wallets) Transactions(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "SESSION_EXPIRED", "session token or API secret is missing, unknown or expired", false)
		return
	}
	limit := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			writeCreditsError(w, r, h.log, models.ErrInvalidLimit)
			return
		}
		limit = n
	}
	page, err := h.credits.Transactions(r.Context(), userID, r.URL.Query().Get("cursor"), limit)
	if err != nil {
		writeCreditsError(w, r, h.log, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, newTransactionsResponse(page))
}
