package pilot

type walletBalance struct {
	BalanceCredits   int64 `json:"balanceCredits"`
	ReservedCredits  int64 `json:"reservedCredits"`
	AvailableCredits int64 `json:"availableCredits"`
}
