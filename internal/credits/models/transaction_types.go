package models

// The wallet history types api/openapi.yaml allows in CreditTransaction.
const (
	TransactionEarned   = "earned"
	TransactionRedeemed = "redeemed"
	TransactionReversed = "reversed"
	TransactionExpired  = "expired"
)
