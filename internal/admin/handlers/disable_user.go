package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// DisableUser is POST /v1/admin/dashboard-users/{userId}/disable. The user's
// token stops working at once.
func (d *Dashboard) DisableUser(w http.ResponseWriter, r *http.Request) {
	u, err := d.admin.DisableDashboardUser(r.Context(), r.PathValue("userId"), time.Now())
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newDashboardUserResponse(u))
}
