package models

// AccountFlows sums an account's entries: what came in before a time, and
// everything that ever left, as positive numbers.
type AccountFlows struct {
	CreditedBefore int64
	DebitedTotal   int64
}
