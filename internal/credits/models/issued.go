package models

// Issued is what a verified engagement paid the user.
type Issued struct {
	CreditsEarned int64
	// AvailableCredits is the wallet after the payment, less reserved credits.
	AvailableCredits int64
}
