package models

// Ledger transaction kinds that move credits in or out of a user's wallet.
const (
	LedgerKindEngagement        = "engagement"
	LedgerKindSandboxEngagement = "sandbox_engagement"
	LedgerKindRedeem            = "redeem_credits"
	LedgerKindReversal          = "reverse_credits"
	LedgerKindExpiry            = "expire_credits"
)
