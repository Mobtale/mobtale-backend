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
	EventRollupInterval     time.Duration
	// EventRollupLookback reaches back past midnight, so the run after it
	// still finishes the day before.
	EventRollupLookback time.Duration
	// The worker marks reservations past their expiry as expired; they stop
	// holding credits at expiry either way.
	RedemptionExpiryInterval time.Duration
	RedemptionExpiryBatch    int
	// Credit expiry runs only when MOBTALE_CREDIT_EXPIRE_AFTER_DAYS is set.
	CreditExpiryInterval time.Duration
	CreditExpiryBatch    int
	// Reconciliation checks engagements and redemptions against the ledger.
	ReconciliationInterval  time.Duration
	ReconciliationLookback  time.Duration
	ReconciliationMaxIssues int
	// The worker sends due webhooks every WebhookDeliveryInterval, up to
	// WebhookDeliveryBatch at a time.
	WebhookDeliveryInterval time.Duration
	WebhookDeliveryBatch    int
}
