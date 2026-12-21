package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/repository"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

// PublisherDelivery returns a publisher's ad requests in f by day and placement.
// The publisher replaces any publisher f names; brand and campaign filters do
// not apply, since a request is made before any campaign is picked.
func (s *Events) PublisherDelivery(ctx context.Context, publisherID string, f models.SummaryFilter) (models.DeliveryReport, error) {
	scoped := rules.ScopeSummaryFilter(f, models.Viewer{PublisherID: publisherID})
	if err := rules.CheckSummaryFilter(scoped, s.settings.MaxSummaryDays); err != nil {
		return models.DeliveryReport{}, err
	}
	days := rules.DayRangeOf(scoped.From, scoped.To, s.settings.DayLocation)
	rows, err := repository.FindDailyDelivery(ctx, s.pool, scoped, days, s.settings.DayLocation.String())
	if err != nil {
		return models.DeliveryReport{}, fmt.Errorf("find daily delivery: %w", err)
	}
	return models.DeliveryReport{Filter: scoped, Rows: rows, Totals: rules.TotalDelivery(rows)}, nil
}
