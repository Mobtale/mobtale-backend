package models

// ProfileChange replaces every detail at once; GSTIN may be empty.
type ProfileChange struct {
	AccountHolderName string
	RegisteredAddress string
	AccountNumber     string
	IFSC              string
	PAN               string
	GSTIN             string
}
