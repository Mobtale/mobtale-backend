package models

// Payable is what Mobtale owes a publisher now, in its two parts, and what it
// has paid the publisher so far. OwedPaise is the sum of the parts.
type Payable struct {
	PublisherID       string
	OwedPaise         int64
	RedeemedPaise     int64
	RevenueSharePaise int64
	PaidOutPaise      int64
}
