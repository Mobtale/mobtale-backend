package models

// EarningsLedger names how an engagement's payment is booked: the ledger
// transaction's idempotency key is EngagementKeyPrefix plus the engagement
// id, and the publisher's share is the entry on its account of PayableAccountType.
type EarningsLedger struct {
	EngagementKeyPrefix string
	PayableAccountType  string
}
