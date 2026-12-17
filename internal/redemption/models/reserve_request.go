package models

type ReserveRequest struct {
	PartnerUserRef string
	OrderRef       string
	AmountCredits  int64
}
