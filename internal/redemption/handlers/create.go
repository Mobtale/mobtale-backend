package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

// Create is POST /v1/redemptions: 201 for a new reservation, 200 when the
// order was reserved before.
func (h *Redemptions) Create(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.callerFrom(r.Context())
	if !ok {
		httpx.WriteError(w, r, http.StatusUnauthorized, "INVALID_API_SECRET", "API secret is missing, unknown or revoked", false)
		return
	}
	var req struct {
		PartnerUserRef string `json:"partnerUserRef"`
		OrderRef       string `json:"orderRef"`
		AmountCredits  int64  `json:"amountCredits"`
	}
	if err := httpx.DecodeJSON(w, r, h.maxBodyBytes, &req); err != nil {
		writeRedemptionError(w, r, h.log, err)
		return
	}
	reserved, err := h.redemptions.Reserve(r.Context(), caller, models.ReserveRequest{
		PartnerUserRef: req.PartnerUserRef, OrderRef: req.OrderRef, AmountCredits: req.AmountCredits,
	}, time.Now())
	if err != nil {
		writeRedemptionError(w, r, h.log, err)
		return
	}
	status := http.StatusOK
	if reserved.Created {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, newRedemptionResponse(reserved.Redemption))
}
