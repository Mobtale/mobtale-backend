package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// MarkRead is POST /v1/dashboard/notifications/read: everything so far is
// read for the caller alone.
func (d *Dashboard) MarkRead(w http.ResponseWriter, r *http.Request) {
	viewer, ok := d.viewerFrom(r.Context())
	if !ok {
		writeNoViewer(w, r)
		return
	}
	if err := d.notices.MarkAllRead(r.Context(), viewer, time.Now()); err != nil {
		writeNoticesError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]int{"unreadCount": 0})
}
