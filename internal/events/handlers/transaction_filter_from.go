package handlers

import (
	"net/http"
	"strconv"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// transactionFilterFrom reads a list filter from the query for publisherID.
// It fails only on a limit that is not a whole number of 1 or more.
func transactionFilterFrom(r *http.Request, publisherID string) (models.TransactionFilter, error) {
	query := r.URL.Query()
	limit := 0
	if raw := query.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 {
			return models.TransactionFilter{}, models.ErrInvalidTransactionFilter
		}
		limit = parsed
	}
	return models.TransactionFilter{
		PublisherID: publisherID, Status: query.Get("status"), Environment: query.Get("environment"),
		AppID: query.Get("appId"), CampaignID: query.Get("campaignId"), Limit: limit, Cursor: query.Get("cursor"),
	}, nil
}
