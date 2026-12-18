package handlers

import (
	"net/http"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// AuditLog is GET /v1/admin/audit-log, newest first.
func (d *Dashboard) AuditLog(w http.ResponseWriter, r *http.Request) {
	limit, ok := readLimit(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	var before int64
	if raw := query.Get("before"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed < 1 {
			writeAdminError(w, r, d.log, models.ErrInvalidAuditCursor)
			return
		}
		before = parsed
	}
	page, err := d.admin.AuditLog(r.Context(), models.AuditFilter{ActorID: query.Get("actorId"), Before: before, Limit: limit})
	if err != nil {
		writeAdminError(w, r, d.log, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, newAuditPageResponse(page))
}
