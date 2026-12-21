package handlers

import (
	"context"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Require lets a request through only for a caller whose role is one of
// allowed; a viewer only reads. A change (any method but GET and HEAD) is
// written to the audit log before it runs.
func (d *Dashboard) Require(allowed []string, next http.HandlerFunc) http.Handler {
	return d.require(allowed, false, next)
}

// RequireSelf is Require for a change to the caller's own account, such as
// their password, which a viewer may make too.
func (d *Dashboard) RequireSelf(allowed []string, next http.HandlerFunc) http.Handler {
	return d.require(allowed, true, next)
}

func (d *Dashboard) require(allowed []string, viewerMayChange bool, next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		read := r.Method == http.MethodGet || r.Method == http.MethodHead
		actor, err := d.admin.Authorize(r.Context(), httpx.BearerToken(r), allowed, !read && !viewerMayChange)
		if err != nil {
			writeAdminError(w, r, d.log, err)
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), actorContextKey{}, actor))
		if read {
			next(w, r)
			return
		}
		d.audited(w, r, actor.ID, next)
	})
}
