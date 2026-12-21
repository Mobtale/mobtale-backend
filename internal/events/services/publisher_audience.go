package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/repository"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

// PublisherAudience counts the distinct users a publisher's apps reached and
// engaged in f, over the whole range and day by day, and how many opened an
// SDK session at all.
func (s *Events) PublisherAudience(ctx context.Context, publisherID string, f models.SummaryFilter) (models.AudienceReport, error) {
	scoped := rules.ScopeSummaryFilter(f, models.Viewer{PublisherID: publisherID})
	if err := rules.CheckSummaryFilter(scoped, s.settings.MaxSummaryDays); err != nil {
		return models.AudienceReport{}, err
	}
	days := rules.DayRangeOf(scoped.From, scoped.To, s.settings.DayLocation)
	totals, err := repository.FindAudienceTotals(ctx, s.pool, scoped, days)
	if err != nil {
		return models.AudienceReport{}, fmt.Errorf("find audience totals: %w", err)
	}
	daily, err := repository.FindDailyAudience(ctx, s.pool, scoped, days, s.settings.DayLocation.String())
	if err != nil {
		return models.AudienceReport{}, fmt.Errorf("find daily audience: %w", err)
	}
	active, err := repository.FindDailyActiveUsers(ctx, s.pool, scoped)
	if err != nil {
		return models.AudienceReport{}, fmt.Errorf("find daily active users: %w", err)
	}
	totals.ActiveUsers, err = repository.FindActiveUsersTotal(ctx, s.pool, scoped)
	if err != nil {
		return models.AudienceReport{}, fmt.Errorf("find active users: %w", err)
	}
	return models.AudienceReport{Filter: scoped, Days: rules.MergeActiveUsers(daily, active), Totals: totals}, nil
}
