package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/repository"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

// DailySummaries returns the summaries the worker has rolled up for the days
// and scope in f.
func (s *Events) DailySummaries(ctx context.Context, f models.SummaryFilter) ([]models.DailySummary, error) {
	if err := rules.CheckSummaryFilter(f, s.settings.MaxSummaryDays); err != nil {
		return nil, err
	}
	summaries, err := repository.FindDailySummaries(ctx, s.pool, f)
	if err != nil {
		return nil, fmt.Errorf("find daily summaries: %w", err)
	}
	return summaries, nil
}
