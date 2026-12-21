package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Announcements is GET /v1/dashboard/announcements: Mobtale's posts for
// everyone and for the caller's audience, newest first.
func (d *Dashboard) Announcements(w http.ResponseWriter, r *http.Request) {
	viewer, ok := d.viewerFrom(r.Context())
	if !ok {
		writeNoViewer(w, r)
		return
	}
	req, ok := pageRequestFrom(r)
	if !ok {
		writeBadLimit(w, r)
		return
	}
	page, err := d.notices.Announcements(r.Context(), viewer, req)
	if err != nil {
		writeNoticesError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newAnnouncementPageResponse(page))
}
