package models

// Event types from api/openapi.yaml's WebhookEvent.
const (
	EventEngagementVerified = "engagement.verified"
	EventCreditsIssued      = "credits.issued"
	EventCreditsRedeemed    = "credits.redeemed"
	EventCampaignPaused     = "campaign.paused"
	EventSDKDeprecated      = "sdk.deprecated"
)
