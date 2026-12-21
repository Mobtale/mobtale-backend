package models

import "time"

// Profile is a publisher's bank and tax details in the clear. It lives only in
// memory: the database holds the numbers sealed.
type Profile struct {
	PublisherID       string
	AccountHolderName string
	RegisteredAddress string
	AccountNumber     string
	IFSC              string
	PAN               string
	GSTIN             string
	UpdatedAt         time.Time
	UpdatedByName     string
}
