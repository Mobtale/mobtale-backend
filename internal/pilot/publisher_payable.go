package pilot

type publisherPayable struct {
	OwedPaise         int64 `json:"owedPaise"`
	RedeemedPaise     int64 `json:"redeemedPaise"`
	RevenueSharePaise int64 `json:"revenueSharePaise"`
	PaidOutPaise      int64 `json:"paidOutPaise"`
}
