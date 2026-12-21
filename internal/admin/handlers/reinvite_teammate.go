package handlers

import (
	"net/http"
	"time"
)

// ReinviteTeammate is POST /v1/dashboard/team/{userId}/invite, for owners: a
// new code for someone who has not set a password yet.
func (d *Dashboard) ReinviteTeammate(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFrom(r.Context())
	issued, err := d.admin.ReinviteTeammate(r.Context(), actor, r.PathValue("userId"), time.Now())
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	writeSecret(w, http.StatusCreated, newIssuedInviteResponse(issued))
}
