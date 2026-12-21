package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Notifications is GET /v1/dashboard/notifications: the caller's brand's,
// publisher's or Mobtale's notifications, newest first.
func (d *Dashboard) Notifications(w http.ResponseWriter, r *http.Request) {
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
	page, err := d.notices.Notifications(r.Context(), viewer, req)
	if err != nil {
		writeNoticesError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newNotificationPageResponse(page))
}
