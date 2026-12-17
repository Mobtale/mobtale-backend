package rules

// One refund per campaign: a retried refund never moves money twice.
func RefundIdempotencyKey(campaignID string) string {
	return "refund:" + campaignID
}
