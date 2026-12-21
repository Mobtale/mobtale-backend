package models

import "time"

// SealedProfile is the stored row: each number sealed under the key named by
// KeyVersion, with its last characters kept apart for display.
type SealedProfile struct {
	PublisherID         string
	AccountHolderName   string
	RegisteredAddress   string
	AccountNumberSealed []byte
	AccountLast4        string
	IFSC                string
	PANSealed           []byte
	PANLast4            string
	GSTINSealed         []byte
	GSTINLast4          string
	KeyVersion          int16
	UpdatedAt           time.Time
	UpdatedBy           string
	UpdatedByName       string
}
