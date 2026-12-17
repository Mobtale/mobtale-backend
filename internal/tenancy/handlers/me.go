package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (p *Partner) Me(w http.ResponseWriter, r *http.Request) {
	partner, ok := PartnerFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "INVALID_API_SECRET", "API secret is missing, unknown or revoked", false)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPartnerIdentityResponse(partner))
}
