package config

import "time"

// Pilot drives `make pilot`, which plays one gig from start to payout against
// a running API and worker. It seeds new tenants on every run and refuses to
// run when MOBTALE_ENV is production.
type Pilot struct {
	BaseURL string
	// WebhookListenAddr is where the pilot's own webhook receiver listens;
	// WebhookURL is how the API reaches it.
	WebhookListenAddr string
	WebhookURL        string
	RequestTimeout    time.Duration
	// WaitTimeout bounds each wait on the worker, so it must outlast
	// MOBTALE_EVENT_ROLLUP_INTERVAL and MOBTALE_WEBHOOK_DELIVERY_INTERVAL.
	WaitTimeout   time.Duration
	PollInterval  time.Duration
	VideoDuration time.Duration
	// CreativeBaseURL is where the seeded campaign says its video lives; the
	// pilot never fetches it.
	CreativeBaseURL string
	PricePaise      int64
	RewardCredits   int64
	FundPaise       int64
	RedeemCredits   int64
}
