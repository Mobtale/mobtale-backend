package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// DayRangeOf spans first to last, both dates included, in loc. Dates are
// carried as midnight UTC so they read the same in every zone; Start and End
// are the real instants, so a day with a clock change keeps its true length.
func DayRangeOf(first, last time.Time, loc *time.Location) models.DayRange {
	firstDay := time.Date(first.Year(), first.Month(), first.Day(), 0, 0, 0, 0, time.UTC)
	lastDay := time.Date(last.Year(), last.Month(), last.Day(), 0, 0, 0, 0, time.UTC)
	return models.DayRange{
		FirstDay: firstDay,
		LastDay:  lastDay,
		Start:    time.Date(firstDay.Year(), firstDay.Month(), firstDay.Day(), 0, 0, 0, 0, loc),
		End:      time.Date(lastDay.Year(), lastDay.Month(), lastDay.Day()+1, 0, 0, 0, 0, loc),
	}
}
