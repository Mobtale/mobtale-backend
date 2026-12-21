package rules

import (
	"slices"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// MergeActiveUsers adds each day's active users to the audience days, adding
// a day that had active users but no gig activity, in day order.
func MergeActiveUsers(days []models.DailyAudience, active []models.DayCount) []models.DailyAudience {
	merged := slices.Clone(days)
	for _, a := range active {
		i := slices.IndexFunc(merged, func(d models.DailyAudience) bool { return d.Day.Equal(a.Day) })
		if i < 0 {
			merged = append(merged, models.DailyAudience{Day: a.Day})
			i = len(merged) - 1
		}
		merged[i].ActiveUsers = a.Count
	}
	slices.SortFunc(merged, func(a, b models.DailyAudience) int { return a.Day.Compare(b.Day) })
	return merged
}
