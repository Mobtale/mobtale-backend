package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// GetPublisher is GET /v1/admin/publishers/{publisherId}.
func (a *Admin) GetPublisher(w http.ResponseWriter, r *http.Request) {
	found, err := a.tenancy.GetPublisher(r.Context(), r.PathValue("publisherId"))
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newPublisherResponse(found))
}
