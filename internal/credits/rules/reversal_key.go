package rules

// ReversalKey is the ledger idempotency key that reverses the transaction
// posted under originalKey, so it is reversed once.
func ReversalKey(originalKey string) string {
	return "reverse:" + originalKey
}
