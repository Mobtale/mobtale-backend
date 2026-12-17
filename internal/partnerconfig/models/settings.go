package models

import "time"

// Settings are the parts of the partner config that come from configuration,
// the same for every partner in the pilot.
type Settings struct {
	CacheTTL           time.Duration
	MinSDKVersion      string
	DailyCompletionCap int
	Credit             Credit
	Theme              Theme
}
