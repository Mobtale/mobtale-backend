package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

func CheckSummaryFilter(f models.SummaryFilter, maxDays int) error {
	if f.From.IsZero() || f.To.IsZero() || f.From.After(f.To) {
		return models.ErrInvalidSummaryRange
	}
	if days := int(f.To.Sub(f.From).Hours()/24) + 1; days > maxDays {
		return models.ErrSummaryRangeTooLong
	}
	if f.Environment != "" && f.Environment != "sandbox" && f.Environment != "live" {
		return models.ErrInvalidEnvironment
	}
	return nil
}
