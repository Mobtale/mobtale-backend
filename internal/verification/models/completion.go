package models

// Completion is a verified engagement's result, the same on every retry.
type Completion struct {
	EngagementID   string
	CreditsEarned  int64
	BalanceCredits int64
}
