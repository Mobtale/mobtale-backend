package rules

// PayoutKey is the ledger idempotency key of a payout, so one transfer to a
// publisher moves money once.
func PayoutKey(publisherID, payoutRef string) string {
	return "payout:" + publisherID + ":" + payoutRef
}
