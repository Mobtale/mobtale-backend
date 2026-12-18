package rules

// SplitPayout takes a payout out of what users redeemed with the publisher
// first, then out of its revenue share. Revenue share is kept as long as
// possible because a reversed engagement takes its share back from there.
func SplitPayout(amountPaise, redeemedPaise int64) (fromRedeemed, fromPayable int64) {
	fromRedeemed = min(amountPaise, max(redeemedPaise, 0))
	return fromRedeemed, amountPaise - fromRedeemed
}
