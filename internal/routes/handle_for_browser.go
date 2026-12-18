package routes

import (
	"net/http"
	"strings"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// handleForBrowser registers an SDK route that the hosted Gig UI calls from a
// browser. With browser origins configured it also answers the route's
// preflight; without them it is an ordinary route. Partner-secret and admin
// routes never go through here, so a browser can't reach them.
func handleForBrowser(mux *http.ServeMux, cors httpx.CORSPolicy, pattern string, h http.Handler) {
	if !cors.IsOn() {
		mux.Handle(pattern, h)
		return
	}
	method, path, _ := strings.Cut(pattern, " ")
	mux.Handle(pattern, httpx.WithCORS(cors, h))
	mux.Handle(http.MethodOptions+" "+path, httpx.CORSPreflight(cors, method))
}
