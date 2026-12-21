package models

import "time"

type Settings struct {
	MaxBatchEvents int
	// MaxPropertiesBytes caps one event's properties once encoded as JSON.
	MaxPropertiesBytes int
	MaxPropertyKeys    int
	// MaxPropertyStringLength caps each string value, counted in characters.
	MaxPropertyStringLength int
	// One session may send at most SessionLimit events in any RateWindow.
	RateWindow   time.Duration
	SessionLimit int
	// DayLocation is the business time zone that daily summaries count in.
	DayLocation *time.Location
	// MaxSummaryDays is the longest range one summaries request may cover.
	MaxSummaryDays int
	// IntegrationRecentWindow is how far back the integration status counts
	// recent events.
	IntegrationRecentWindow time.Duration
}
