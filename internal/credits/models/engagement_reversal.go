package models

// EngagementReversal takes back what a verified engagement paid: the user's
// credits, the publisher's and Mobtale's shares, and the price back into the
// campaign's budget.
type EngagementReversal struct {
	EngagementID  string
	PartnerUserID string
	Reason        string
}
