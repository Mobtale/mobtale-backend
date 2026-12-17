package config

import "time"

type Worker struct {
	LedgerIntegrityInterval time.Duration
	SessionCleanupInterval  time.Duration
	SessionRetention        time.Duration
	SessionCleanupBatch     int
	CampaignExpiryInterval  time.Duration
	CampaignExpiryBatch     int
}
