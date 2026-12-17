package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (h *Sessions) Create(w http.ResponseWriter, r *http.Request) {
	partner, ok := h.partnerFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "INVALID_API_SECRET", "API secret is missing, unknown or revoked", false)
		return
	}
	var req struct {
		PartnerUserRef string `json:"partnerUserRef"`
	}
	if err := httpx.DecodeJSON(w, r, h.maxBodyBytes, &req); err != nil {
		writeSessionError(w, r, h.log, err)
		return
	}
	issued, err := h.sessions.CreateSession(r.Context(), partner, req.PartnerUserRef)
	if err != nil {
		writeSessionError(w, r, h.log, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusCreated, newSessionResponse(issued))
}
