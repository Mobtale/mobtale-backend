package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// CreateApp is POST /v1/dashboard/apps.
func (d *Dashboard) CreateApp(w http.ResponseWriter, r *http.Request) {
	publisherID, ok := d.publisherFrom(r.Context())
	if !ok {
		writeNotPublisher(w, r)
		return
	}
	var req struct {
		Name     string `json:"name"`
		Platform string `json:"platform"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	app, err := d.tenancy.CreateApp(r.Context(), publisherID, req.Name, req.Platform)
	if err != nil {
		writeTenancyError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newAppResponse(app))
}
