package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// CreateInvite is POST /v1/admin/invites: a super admin inviting someone,
// usually the first owner of a brand or publisher. The response holds the
// only copy of the invite code.
func (d *Dashboard) CreateInvite(w http.ResponseWriter, r *http.Request) {
	actor, _ := ActorFrom(r.Context())
	var req struct {
		Name        string `json:"name"`
		Email       string `json:"email"`
		Role        string `json:"role"`
		BrandID     string `json:"brandId"`
		PublisherID string `json:"publisherId"`
		TeamRole    string `json:"teamRole"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	issued, err := d.admin.Invite(r.Context(), models.NewInvite{
		Name: req.Name, Email: req.Email, Role: req.Role, BrandID: req.BrandID, PublisherID: req.PublisherID,
		TeamRole: req.TeamRole, InvitedBy: actor.ID,
	}, time.Now())
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	writeSecret(w, http.StatusCreated, newIssuedInviteResponse(issued))
}
