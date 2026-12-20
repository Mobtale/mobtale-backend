package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// GetApp is GET /v1/admin/apps/{appId}.
func (a *Admin) GetApp(w http.ResponseWriter, r *http.Request) {
	found, err := a.tenancy.GetApp(r.Context(), r.PathValue("appId"))
	if err != nil {
		writeTenancyError(w, r, a.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newAppResponse(found))
}
