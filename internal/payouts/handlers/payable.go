package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Payable is GET /v1/admin/publishers/{publisherId}/payable.
func (a *Admin) Payable(w http.ResponseWriter, r *http.Request) {
	owed, err := a.payouts.Payable(r.Context(), r.PathValue("publisherId"))
	if err != nil {
		writePayoutError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPayableResponse(owed))
}
