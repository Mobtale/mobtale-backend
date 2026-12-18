package rules

// ExpirablePaise is how much of a wallet has expired. Spends use the oldest
// credits first, so what was earned before the cutoff, less everything that
// ever left the wallet and what open reservations hold, is what is left of
// the old credits. It is rounded down to whole credits and never negative.
func ExpirablePaise(earnedBeforePaise, debitedTotalPaise, reservedPaise, creditValuePaise int64) int64 {
	left := earnedBeforePaise - debitedTotalPaise - reservedPaise
	if left <= 0 || creditValuePaise <= 0 {
		return 0
	}
	return left - left%creditValuePaise
}
