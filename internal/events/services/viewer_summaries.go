package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

// ViewerSummaries returns the daily summaries in f that v may see. A brand
// gets only its campaigns' rows and a publisher only its own apps' rows,
// whatever f asks for. It returns the filter it used.
func (s *Events) ViewerSummaries(ctx context.Context, v models.Viewer, f models.SummaryFilter) (models.SummaryFilter, []models.DailySummary, error) {
	scoped := rules.ScopeSummaryFilter(f, v)
	summaries, err := s.DailySummaries(ctx, scoped)
	return scoped, summaries, err
}
