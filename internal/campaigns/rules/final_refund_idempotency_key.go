package rules

// The refund of what a campaign held back for gigs in progress, once they
// have all finished or expired. One per campaign, apart from the refund made
// when it ended.
func FinalRefundIdempotencyKey(campaignID string) string {
	return RefundIdempotencyKey(campaignID) + ":final"
}
