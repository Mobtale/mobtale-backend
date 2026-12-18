package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Create is POST /v1/admin/publishers/{publisherId}/payouts: 201 for a new
// payout, 200 when this payoutRef was already recorded with this amount.
func (a *Admin) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PayoutRef   string `json:"payoutRef"`
		AmountPaise int64  `json:"amountPaise"`
	}
	if err := httpx.DecodeJSON(w, r, a.maxBodyBytes, &req); err != nil {
		writePayoutError(w, r, a.log, err)
		return
	}
	payout, err := a.payouts.PayOut(r.Context(), r.PathValue("publisherId"), req.PayoutRef, req.AmountPaise, time.Now())
	if err != nil {
		writePayoutError(w, r, a.log, err)
		return
	}
	status := http.StatusCreated
	if payout.Replayed {
		status = http.StatusOK
	}
	httpx.WriteJSON(w, status, newPayoutResponse(payout))
}
