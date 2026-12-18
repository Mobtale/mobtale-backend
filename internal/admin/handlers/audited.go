package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// audited refuses the change when its audit entry cannot be written, so no
// change runs unrecorded. The status is recorded even if the caller hangs up.
func (d *Dashboard) audited(w http.ResponseWriter, r *http.Request, actorID string, next http.HandlerFunc) {
	requestID := httpx.RequestIDFrom(r.Context())
	entryID, err := d.admin.BeginAudit(r.Context(), models.AuditStart{
		ActorID: actorID, Method: r.Method, Pattern: r.Pattern, RequestID: requestID, PathValue: r.PathValue,
	}, time.Now())
	if err != nil {
		d.log.Error("audit entry not written", "error", err, "request_id", requestID)
		httpx.WriteError(w, r, http.StatusServiceUnavailable, "AUDIT_UNAVAILABLE", "the audit log could not be written; nothing was changed", true)
		return
	}
	recorder := &statusWriter{ResponseWriter: w, status: http.StatusOK}
	next(recorder, r)
	if err := d.admin.FinishAudit(context.WithoutCancel(r.Context()), entryID, recorder.status, time.Now()); err != nil {
		d.log.Error("audit entry not finished", "error", err, "request_id", requestID, "audit_id", entryID)
	}
}
