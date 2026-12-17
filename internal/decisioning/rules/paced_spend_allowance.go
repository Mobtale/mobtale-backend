package rules

import "time"

const fullBasisPoints = 10_000

// PacedSpendAllowance is how much of a daily budget may be spent by now if
// it is spread evenly across the day, plus a slack share of the daily budget,
// never more than the daily budget. Whole seconds, rounded down.
func PacedSpendAllowance(dailyBudgetPaise int64, now, dayStart, dayEnd time.Time, slackBasisPoints int64) int64 {
	daySeconds := int64(dayEnd.Sub(dayStart) / time.Second)
	elapsedSeconds := min(max(int64(now.Sub(dayStart)/time.Second), 0), daySeconds)
	allowance := mulDiv(dailyBudgetPaise, elapsedSeconds, daySeconds) + mulDiv(dailyBudgetPaise, slackBasisPoints, fullBasisPoints)
	return min(allowance, dailyBudgetPaise)
}

// mulDiv is a*b/c rounded down for non-negative a, b <= c, without the
// overflow of multiplying first.
func mulDiv(a, b, c int64) int64 {
	return a/c*b + a%c*b/c
}
