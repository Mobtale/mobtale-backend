package rules

import "strconv"

// ExpiryKey is the ledger idempotency key of one expiry from a wallet. Every
// expiry adds to what has left the wallet, so the next one has a new key,
// while two runs that saw the same wallet post once.
func ExpiryKey(walletAccountID, debitedTotalPaise int64) string {
	return "credit-expiry:" + strconv.FormatInt(walletAccountID, 10) + ":" + strconv.FormatInt(debitedTotalPaise, 10)
}
