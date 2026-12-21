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
	// EarningsLedger says where a publisher's share of each engagement is
	// booked, so reports can read it without knowing the credits module.
	EarningsLedger EarningsLedger
	// Engagement and redemption lists page with these sizes.
	PageSizeDefault int
	PageSizeMax     int
}
