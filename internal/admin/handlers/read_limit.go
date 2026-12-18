package handlers

import (
	"net/http"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
)

// readLimit reads ?limit=; 0 means none was asked for. On a bad value it
// writes the error and returns false.
func readLimit(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := r.URL.Query().Get("limit")
	if raw == "" {
		return 0, true
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit < 1 {
		httpx.WriteError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "limit must be a whole number of 1 or more", false)
		return 0, false
	}
	return limit, true
}
