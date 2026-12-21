package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/repository"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

// PublisherCommerce adds up the orders a publisher's users paid for partly
// with credits in f, by the day they were confirmed. Redemptions carry no app,
// so an app or campaign in f is not applied.
func (s *Events) PublisherCommerce(ctx context.Context, publisherID string, f models.SummaryFilter) (models.CommerceReport, error) {
	scoped := rules.ScopeSummaryFilter(f, models.Viewer{PublisherID: publisherID})
	if err := rules.CheckSummaryFilter(scoped, s.settings.MaxSummaryDays); err != nil {
		return models.CommerceReport{}, err
	}
	days := rules.DayRangeOf(scoped.From, scoped.To, s.settings.DayLocation)
	daily, err := repository.FindDailyCommerce(ctx, s.pool, scoped, days, s.settings.DayLocation.String())
	if err != nil {
		return models.CommerceReport{}, fmt.Errorf("find daily commerce: %w", err)
	}
	return models.CommerceReport{Filter: scoped, Days: daily, Totals: rules.AddCommerceCounts(daily)}, nil
}
