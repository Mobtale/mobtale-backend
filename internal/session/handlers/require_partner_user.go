package handlers

import (
	"context"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// PartnerUserRefParam is the query parameter a partner backend names its user by.
const PartnerUserRefParam = "partnerUserRef"

// RequirePartnerUser guards routes a partner backend calls about one of its
// users. It runs after the partner's secret is checked, and finds the user by
// partnerUserRef without creating one; PartnerUserFrom then gives the user's
// id, or "" for a user the partner has never sent.
func (h *Sessions) RequirePartnerUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		partner, ok := h.partnerFrom(r.Context())
		if !ok {
			httpx.WriteError(w, r, http.StatusUnauthorized, "INVALID_API_SECRET", "API secret is missing, unknown or revoked", false)
			return
		}
		id, _, err := h.sessions.FindPartnerUserID(r.Context(), partner, r.URL.Query().Get(PartnerUserRefParam))
		if err != nil {
			writeSessionError(w, r, h.log, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), partnerUserContextKey{}, id)))
	})
}
