package models

// Keys of the ledger metadata credits write and read back for history.
const (
	MetadataEngagementID = "engagement_id"
	MetadataCampaignID   = "campaign_id"
	MetadataBrandName    = "brand_name"
	MetadataOrderRef     = "order_ref"
	MetadataRedemptionID = "redemption_id"
	// MetadataExpiredBefore is the time before which earned credits expired.
	MetadataExpiredBefore = "expired_before"
	// MetadataReversalReason is why an engagement's payment was reversed.
	MetadataReversalReason = "reversal_reason"
)
