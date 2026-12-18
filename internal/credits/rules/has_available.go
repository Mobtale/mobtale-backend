package rules

// HasAvailable reports whether a wallet can give up amountPaise without
// touching what open redemptions reserve.
func HasAvailable(balancePaise, reservedPaise, amountPaise int64) bool {
	return balancePaise-reservedPaise >= amountPaise
}
