package models

// Reserved is a reservation and whether this call made it (false when the
// order was reserved before).
type Reserved struct {
	Redemption Redemption
	Created    bool
}
