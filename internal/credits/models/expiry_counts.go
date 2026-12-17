package models

// ExpiryCounts says what one expiry run did.
type ExpiryCounts struct {
	Wallets      int
	ExpiredPaise int64
}
