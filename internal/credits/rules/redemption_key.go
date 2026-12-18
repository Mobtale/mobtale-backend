package rules

// RedemptionKey is the ledger idempotency key of a confirmed redemption, so
// one redemption spends once.
func RedemptionKey(redemptionID string) string {
	return "redemption:" + redemptionID
}
