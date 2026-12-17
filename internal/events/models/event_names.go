package models

// The event names api/openapi.yaml allows in SdkEventName.
const (
	EventSDKInitialized  = "sdk_initialized"
	EventSDKInitFailed   = "sdk_init_failed"
	EventGigZoneOpened   = "gig_zone_opened"
	EventGigImpression   = "gig_impression"
	EventGigOpened       = "gig_opened"
	EventGigStarted      = "gig_started"
	EventGigProgress     = "gig_progress"
	EventGigAbandoned    = "gig_abandoned"
	EventGigCompleted    = "gig_completed"
	EventCreditsRedeemed = "credits_redeemed"
	EventErrorOccurred   = "error_occurred"
)
