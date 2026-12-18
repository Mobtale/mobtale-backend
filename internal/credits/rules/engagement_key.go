package rules

// EngagementKey is the ledger idempotency key of an engagement's payment, so
// one engagement pays once however often it is retried.
func EngagementKey(engagementID string) string {
	return "engagement:" + engagementID
}
