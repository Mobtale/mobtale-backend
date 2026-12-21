package handlers

import (
	"net/http"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

// ticketFilterFrom reads ?status=, ?limit= and ?cursor=; false means limit
// was not a whole number of 1 or more.
func ticketFilterFrom(r *http.Request) (models.TicketFilter, bool) {
	query := r.URL.Query()
	f := models.TicketFilter{Status: query.Get("status"), Cursor: query.Get("cursor")}
	if raw := query.Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 {
			return models.TicketFilter{}, false
		}
		f.Limit = limit
	}
	return f, true
}
