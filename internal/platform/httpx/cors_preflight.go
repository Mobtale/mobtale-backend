package httpx

import (
	"net/http"
	"strconv"
)

// CORSPreflight answers a browser's OPTIONS check for one route. Only an
// allowed origin asking for the route's own method gets permission.
func CORSPreflight(p CORSPolicy, method string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		w.Header().Add("Vary", "Access-Control-Request-Method")
		w.Header().Add("Vary", "Access-Control-Request-Headers")
		origin := r.Header.Get("Origin")
		if !p.Allows(origin) || r.Header.Get("Access-Control-Request-Method") != method {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", method)
		w.Header().Set("Access-Control-Allow-Headers", corsAllowedRequestHeaders)
		w.Header().Set("Access-Control-Max-Age", strconv.Itoa(int(p.maxAge.Seconds())))
		w.WriteHeader(http.StatusNoContent)
	})
}
