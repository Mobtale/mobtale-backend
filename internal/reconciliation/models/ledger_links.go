package models

// LedgerLinks says how ledger transactions point back at the records that
// caused them: the idempotency key prefixes and kinds credits writes.
type LedgerLinks struct {
	EngagementKeyPrefix string
	EngagementKinds     []string
	RedemptionKeyPrefix string
	RedemptionKind      string
	WalletAccountType   string
	// ReversalKeyPrefix and ReversalKind are how credits posts the reversal
	// of an engagement's payment.
	ReversalKeyPrefix string
	ReversalKind      string
}
