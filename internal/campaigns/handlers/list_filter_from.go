package handlers

import (
	"net/http"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

// listFilterFrom reads a campaign list filter from the query.
func listFilterFrom(r *http.Request) (models.ListFilter, error) {
	query := r.URL.Query()
	limit := 0
	if raw := query.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			return models.ListFilter{}, models.ErrInvalidLimit
		}
		limit = parsed
	}
	return models.ListFilter{
		BrandID: query.Get("brandId"),
		Status:  query.Get("status"),
		Limit:   limit,
		Cursor:  query.Get("cursor"),
	}, nil
}
