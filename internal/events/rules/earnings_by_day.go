package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

// EarningsByDay adds up rows per day, in the order days first appear; rows
// come sorted by day, so the result is too.
func EarningsByDay(rows []models.DailyEarnings) []models.DayEarnings {
	days := []models.DayEarnings{}
	for _, row := range rows {
		if n := len(days); n > 0 && days[n-1].Day.Equal(row.Day) {
			addEarnings(&days[n-1].Counts, row.Counts)
			continue
		}
		days = append(days, models.DayEarnings{Day: row.Day, Counts: row.Counts})
	}
	return days
}
