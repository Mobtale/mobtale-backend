package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (a *Admin) CreateBrand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := httpx.DecodeJSON(w, r, a.maxBodyBytes, &req); err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	brand, err := a.tenancy.CreateBrand(r.Context(), req.Name)
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newBrandResponse(brand))
}
