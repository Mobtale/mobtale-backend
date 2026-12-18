package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/repository"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

// ViewerPerformance returns the daily campaign funnel in f that v may see,
// scoped as ViewerSummaries is, with totals over every row.
func (s *Events) ViewerPerformance(ctx context.Context, v models.Viewer, f models.SummaryFilter) (models.PerformanceReport, error) {
	scoped := rules.ScopeSummaryFilter(f, v)
	if err := rules.CheckSummaryFilter(scoped, s.settings.MaxSummaryDays); err != nil {
		return models.PerformanceReport{}, err
	}
	days := rules.DayRangeOf(scoped.From, scoped.To, s.settings.DayLocation)
	rows, err := repository.FindDailyPerformance(ctx, s.pool, scoped, days, s.settings.DayLocation.String())
	if err != nil {
		return models.PerformanceReport{}, fmt.Errorf("find daily performance: %w", err)
	}
	report := models.PerformanceReport{Filter: scoped, Rows: rows, Totals: rules.TotalPerformance(rows), ShowMoney: rules.ShowsMoney(v)}
	if !report.ShowMoney {
		report.Totals.SpentPaise = 0
		for i := range report.Rows {
			report.Rows[i].Counts.SpentPaise = 0
		}
	}
	return report, nil
}
