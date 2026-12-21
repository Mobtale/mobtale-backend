package httpx

import "net/http"

// WithoutNullCharacters refuses a request whose path or query holds a null
// character before any handler sees it: Postgres can't store or compare one,
// so it would otherwise end as a 500, or as a refused audit entry.
func WithoutNullCharacters(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hasNullCharacter(r) {
			WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "the request holds a null character, which no value may hold", false)
			return
		}
		next.ServeHTTP(w, r)
	})
}
