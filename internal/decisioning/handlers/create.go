package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (h *AdRequests) Create(w http.ResponseWriter, r *http.Request) {
	requester, ok := h.requesterFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "SESSION_EXPIRED", "session token is missing, unknown or expired", true)
		return
	}
	var req struct {
		PlacementID string `json:"placementId"`
		MaxGigs     *int   `json:"maxGigs"`
	}
	if err := httpx.DecodeJSON(w, r, h.maxBodyBytes, &req); err != nil {
		writeDecisionError(w, r, h.log, err)
		return
	}
	decision, err := h.decisioning.Decide(r.Context(), requester, models.AdRequest{PlacementID: req.PlacementID, MaxGigs: req.MaxGigs})
	if err != nil {
		writeDecisionError(w, r, h.log, err)
		return
	}
	// Each delivery is bound to this user, so no cache may keep it.
	w.Header().Set("Cache-Control", "no-store")
	httpx.WriteJSON(w, http.StatusOK, newAdResponse(decision))
}
