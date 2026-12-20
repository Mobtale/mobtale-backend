package rules

// RefundablePaise is what can go back to the brand now: the budget left,
// less what is still held for gigs in progress.
func RefundablePaise(left, held int64) int64 {
	if left <= held {
		return 0
	}
	return left - held
}
