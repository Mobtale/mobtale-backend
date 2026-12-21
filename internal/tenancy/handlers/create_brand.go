package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func (a *Admin) CreateBrand(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Category string `json:"category"`
	}
	if err := httpx.DecodeJSON(w, r, a.maxBodyBytes, &req); err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	if req.Category == "" {
		req.Category = models.CategoryOther
	}
	brand, err := a.tenancy.CreateBrandInCategory(r.Context(), req.Name, req.Category)
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newBrandResponse(brand))
}
