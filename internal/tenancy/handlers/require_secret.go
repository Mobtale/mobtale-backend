package handlers

import (
	"context"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func (p *Partner) RequireSecret(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		partner, err := p.tenancy.AuthenticatePartner(r.Context(), httpx.BearerToken(r))
		if err != nil {
			writeTenancyError(w, r, p.log, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), partnerContextKey{}, partner)))
	})
}
