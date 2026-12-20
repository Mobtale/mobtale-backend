package models

type PayoutPage struct {
	Items []Payout
	// NextCursor asks for the next page; empty on the last.
	NextCursor string
}
