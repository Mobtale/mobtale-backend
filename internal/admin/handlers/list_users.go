package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// ListUsers is GET /v1/admin/dashboard-users.
func (d *Dashboard) ListUsers(w http.ResponseWriter, r *http.Request) {
	limit, ok := readLimit(w, r)
	if !ok {
		return
	}
	page, err := d.admin.ListDashboardUsers(r.Context(), models.DashboardUserFilter{After: r.URL.Query().Get("after"), Limit: limit})
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newDashboardUserPageResponse(page))
}
