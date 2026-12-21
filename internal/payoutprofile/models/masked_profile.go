package models

import "time"

// MaskedProfile shows enough of a publisher's details to recognise them: the
// holder, the branch code and the last characters of each number.
type MaskedProfile struct {
	PublisherID       string
	AccountHolderName string
	RegisteredAddress string
	AccountLast4      string
	IFSC              string
	PANLast4          string
	GSTINLast4        string
	UpdatedAt         time.Time
	UpdatedByName     string
}
