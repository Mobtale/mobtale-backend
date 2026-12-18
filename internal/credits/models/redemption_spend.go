package models

// RedemptionSpend is a confirmed redemption the wallet pays out.
type RedemptionSpend struct {
	RedemptionID  string
	PartnerUserID string
	PublisherID   string
	OrderRef      string
	AmountPaise   int64
}
