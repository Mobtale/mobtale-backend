package handlers

import (
	"context"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// RequireSession guards SDK routes: the request must carry a live session
// token, and the handler reads who it acts for with SessionFrom.
func (h *Sessions) RequireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, err := h.sessions.AuthenticateSession(r.Context(), httpx.BearerToken(r))
		if err != nil {
			writeSessionError(w, r, h.log, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionContextKey{}, session)))
	})
}
