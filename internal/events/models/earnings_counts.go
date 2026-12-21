package models

// EarningsCounts is a publisher's share of verified engagements: those that
// still stand, and those reversed since, whose share was taken back.
type EarningsCounts struct {
	Verified      int64
	Reversed      int64
	EarnedPaise   int64
	ReversedPaise int64
}
