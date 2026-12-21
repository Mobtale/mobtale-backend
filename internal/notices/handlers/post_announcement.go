package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// PostAnnouncement is POST /v1/admin/announcements.
func (d *Dashboard) PostAnnouncement(w http.ResponseWriter, r *http.Request) {
	viewer, ok := d.viewerFrom(r.Context())
	if !ok {
		writeNoViewer(w, r)
		return
	}
	var req struct {
		Audience string `json:"audience"`
		Title    string `json:"title"`
		Body     string `json:"body"`
	}
	if err := httpx.DecodeJSON(w, r, d.maxBodyBytes, &req); err != nil {
		writeNoticesError(w, r, d.log, err)
		return
	}
	posted, err := d.notices.PostAnnouncement(r.Context(), viewer.UserID, models.NewAnnouncement{Audience: req.Audience, Title: req.Title, Body: req.Body}, time.Now())
	if err != nil {
		writeNoticesError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, newAnnouncementResponse(posted))
}
