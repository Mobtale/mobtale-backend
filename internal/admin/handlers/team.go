package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Team is GET /v1/dashboard/team: everyone on the caller's brand or publisher.
func (d *Dashboard) Team(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFrom(r.Context())
	users, err := d.admin.Team(r.Context(), actor)
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	items := make([]dashboardUserResponse, 0, len(users))
	for _, u := range users {
		items = append(items, newDashboardUserResponse(u))
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
}
