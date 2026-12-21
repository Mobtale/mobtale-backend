package handlers

import (
	"net/http"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

func writeNoCaller(w http.ResponseWriter, r *http.Request) {
	httpx.WriteError(w, r, http.StatusForbidden, "FORBIDDEN", "this dashboard user belongs to no brand or publisher", false)
}
