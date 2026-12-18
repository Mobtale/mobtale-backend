package models

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
)

// Settings are the parts of the partner config that come from configuration,
// the same for every partner in the pilot.
type Settings struct {
	CacheTTL           time.Duration
	MinSDKVersion      string
	DailyCompletionCap int
	Credit             Credit
	Theme              Theme
	// DeprecatedBelow marks accepted SDKs older than it as deprecated. Nil
	// turns the notice off.
	DeprecatedBelow *sdkclient.Version
}
