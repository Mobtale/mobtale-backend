package models

// The checks a reconciliation run makes.
const (
	// A verified engagement the ledger never paid.
	CheckUnpaidEngagement = "unpaid_engagement"
	// A ledger payment for an engagement that is not verified.
	CheckPaymentWithoutEngagement = "payment_without_engagement"
	// A payment whose wallet credit differs from the credits the engagement says it earned.
	CheckRewardMismatch = "reward_mismatch"
	// A confirmed redemption the ledger never spent.
	CheckUnspentRedemption = "unspent_redemption"
	// A ledger spend for a redemption that is not confirmed.
	CheckSpendWithoutRedemption = "spend_without_redemption"
	// A spend whose wallet debit differs from the redemption's amount.
	CheckSpendMismatch = "spend_mismatch"
	// A reversed engagement the ledger never reversed.
	CheckUnpostedReversal = "unposted_reversal"
	// A ledger reversal for an engagement that is not marked reversed.
	CheckReversalWithoutEngagement = "reversal_without_engagement"
)
