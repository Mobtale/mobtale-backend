package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/repository"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

// PublisherEarnings returns a publisher's share of the engagements verified
// in f, by day, placement and campaign, as the ledger booked it.
func (s *Events) PublisherEarnings(ctx context.Context, publisherID string, f models.SummaryFilter) (models.EarningsReport, error) {
	scoped := rules.ScopeSummaryFilter(f, models.Viewer{PublisherID: publisherID})
	if err := rules.CheckSummaryFilter(scoped, s.settings.MaxSummaryDays); err != nil {
		return models.EarningsReport{}, err
	}
	days := rules.DayRangeOf(scoped.From, scoped.To, s.settings.DayLocation)
	rows, err := repository.FindDailyEarnings(ctx, s.pool, scoped, days, s.settings.DayLocation.String(), s.settings.EarningsLedger)
	if err != nil {
		return models.EarningsReport{}, fmt.Errorf("find daily earnings: %w", err)
	}
	impressions, err := repository.FindImpressions(ctx, s.pool, scoped, days)
	if err != nil {
		return models.EarningsReport{}, fmt.Errorf("find impressions: %w", err)
	}
	return models.EarningsReport{
		Filter: scoped, Rows: rows, Days: rules.EarningsByDay(rows), Placements: rules.EarningsByPlacement(rows),
		Totals: rules.TotalEarnings(rows), Impressions: impressions,
	}, nil
}
