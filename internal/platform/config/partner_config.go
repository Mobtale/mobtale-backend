package config

import "time"

// PartnerConfig is what GET /v1/partner/config serves beyond the credit,
// caps and SDK floor set elsewhere. The pilot has one publisher, so the
// theme is set here for every partner until partners can set their own.
type PartnerConfig struct {
	// CacheTTL is how long the SDK may keep the config before fetching it again.
	CacheTTL time.Duration
	Theme    Theme
}
