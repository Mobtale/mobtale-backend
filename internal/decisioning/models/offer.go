package models

// Offer is a campaign chosen for a user, with the open delivery they were
// already shown for it, if any, so it is shown again rather than held twice.
type Offer struct {
	Candidate Candidate
	Open      *Delivery
}
