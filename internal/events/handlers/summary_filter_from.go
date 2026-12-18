package handlers

import (
	"net/http"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// summaryFilterFrom reads the report filter from the query. It fails only
// when from or to is not a date; the service checks the rest.
func summaryFilterFrom(r *http.Request) (models.SummaryFilter, error) {
	query := r.URL.Query()
	from, fromErr := time.Parse(summaryDateLayout, query.Get("from"))
	to, toErr := time.Parse(summaryDateLayout, query.Get("to"))
	if fromErr != nil || toErr != nil {
		return models.SummaryFilter{}, models.ErrInvalidSummaryRange
	}
	return models.SummaryFilter{
		From: from, To: to,
		BrandID: query.Get("brandId"), PublisherID: query.Get("publisherId"), AppID: query.Get("appId"),
		CampaignID: query.Get("campaignId"), Environment: query.Get("environment"),
	}, nil
}
