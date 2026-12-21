package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// SetBrandCategory is PUT /v1/admin/brands/{brandId}/category.
func (a *Admin) SetBrandCategory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Category string `json:"category"`
	}
	if err := httpx.DecodeJSON(w, r, a.maxBodyBytes, &req); err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	brand, err := a.tenancy.SetBrandCategory(r.Context(), r.PathValue("brandId"), req.Category)
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newBrandResponse(brand))
}
