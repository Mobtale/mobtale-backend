package config

import "time"

type Worker struct {
	LedgerIntegrityInterval time.Duration
	SessionCleanupInterval  time.Duration
	SessionRetention        time.Duration
	SessionCleanupBatch     int
	CampaignExpiryInterval  time.Duration
	CampaignExpiryBatch     int
	DecisionCleanupInterval time.Duration
	DecisionRetention       time.Duration
	DecisionCleanupBatch    int
	EventCleanupInterval    time.Duration
	EventRetention          time.Duration
	EventCleanupBatch       int
}
