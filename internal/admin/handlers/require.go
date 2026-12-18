package handlers

import (
	"context"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Require lets a request through only for a caller whose role is one of
// allowed. A change (any method but GET and HEAD) is written to the audit
// log before it runs.
func (d *Dashboard) Require(allowed []string, next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		actor, err := d.admin.Authorize(r.Context(), httpx.BearerToken(r), allowed)
		if err != nil {
			writeAdminError(w, r, d.log, err)
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), actorContextKey{}, actor))
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			next(w, r)
			return
		}
		d.audited(w, r, actor.ID, next)
	})
}
