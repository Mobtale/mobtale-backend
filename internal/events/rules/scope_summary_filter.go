package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

// ScopeSummaryFilter narrows f to what v may see. The viewer's own brand and
// publisher replace whatever the request asked for, so a caller can never
// widen its scope through the query.
func ScopeSummaryFilter(f models.SummaryFilter, v models.Viewer) models.SummaryFilter {
	if v.BrandID != "" {
		f.BrandID = v.BrandID
	}
	if v.PublisherID != "" {
		f.PublisherID = v.PublisherID
	}
	return f
}
