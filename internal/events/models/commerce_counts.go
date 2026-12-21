package models

// CommerceCounts adds up confirmed redemptions: how many, how many came with
// the order's total, those totals, and the credits' worth spent on them.
type CommerceCounts struct {
	Confirmed       int64
	OrdersWithTotal int64
	OrderTotalPaise int64
	RedeemedPaise   int64
	// Credits' worth spent on the orders that came with a total.
	RedeemedOnTotalledPaise int64
}
