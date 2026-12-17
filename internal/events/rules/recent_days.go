package rules

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// RecentDays covers every day in loc from the one holding now-lookback to
// today, so a run just after midnight still finishes yesterday.
func RecentDays(now time.Time, lookback time.Duration, loc *time.Location) models.DayRange {
	return DayRangeOf(now.Add(-lookback).In(loc), now.In(loc), loc)
}
