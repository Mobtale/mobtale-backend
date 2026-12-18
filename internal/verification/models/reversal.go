package models

// Reversal is what reversing an engagement asks the wallet to take back.
type Reversal struct {
	EngagementID  string
	PartnerUserID string
	Reason        string
}
