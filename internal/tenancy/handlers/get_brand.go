package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// GetBrand is GET /v1/admin/brands/{brandId}.
func (a *Admin) GetBrand(w http.ResponseWriter, r *http.Request) {
	found, err := a.tenancy.GetBrand(r.Context(), r.PathValue("brandId"))
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newBrandResponse(found))
}
