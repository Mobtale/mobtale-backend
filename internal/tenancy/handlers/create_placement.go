package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (a *Admin) CreatePlacement(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string   `json:"name"`
		GigTypes []string `json:"gigTypes"`
	}
	if err := httpx.DecodeJSON(w, r, a.maxBodyBytes, &req); err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	placement, err := a.tenancy.CreatePlacement(r.Context(), r.PathValue("appId"), req.Name, req.GigTypes)
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newPlacementResponse(placement))
}
