package handlers

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// Comparing digests keeps the comparison constant-time even when lengths differ.
func RequireAdminToken(token string, next http.Handler) http.Handler {
	want := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := sha256.Sum256([]byte(httpx.BearerToken(r)))
		if token == "" || subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
			httpx.WriteError(w, r, http.StatusUnauthorized, "INVALID_ADMIN_TOKEN", "admin token is missing or wrong", false)
			return
		}
		next.ServeHTTP(w, r)
	})
}
