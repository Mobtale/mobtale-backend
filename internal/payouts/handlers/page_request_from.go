package handlers

import (
	"net/http"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

// pageRequestFrom reads ?limit= and ?cursor=; false means limit was not a
// whole number of 1 or more.
func pageRequestFrom(r *http.Request) (models.PageRequest, bool) {
	query := r.URL.Query()
	req := models.PageRequest{Cursor: query.Get("cursor")}
	if raw := query.Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 {
			return models.PageRequest{}, false
		}
		req.Limit = limit
	}
	return req, true
}
