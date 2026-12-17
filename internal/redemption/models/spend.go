package models

// Spend is what a confirmed redemption asks the wallet to take.
type Spend struct {
	RedemptionID  string
	PartnerUserID string
	PublisherID   string
	OrderRef      string
	AmountPaise   int64
}
