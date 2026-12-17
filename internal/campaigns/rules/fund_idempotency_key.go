package rules

// Scoped by campaign so two campaigns can use the same client key.
func FundIdempotencyKey(campaignID, clientKey string) string {
	return "fund:" + campaignID + ":" + clientKey
}
