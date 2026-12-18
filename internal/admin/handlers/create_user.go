package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// CreateUser is POST /v1/admin/dashboard-users. The response holds the only
// copy of the user's token.
func (d *Dashboard) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Role        string `json:"role"`
		BrandID     string `json:"brandId"`
		PublisherID string `json:"publisherId"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	issued, err := d.admin.CreateDashboardUser(r.Context(), models.NewDashboardUser{
		Name: req.Name, Role: req.Role, BrandID: req.BrandID, PublisherID: req.PublisherID,
	}, time.Now())
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newIssuedDashboardUserResponse(issued))
}
