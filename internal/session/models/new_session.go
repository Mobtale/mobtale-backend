package models

import "time"

type NewSession struct {
	ID            string
	PartnerUserID string
	PublisherID   string
	AppID         string
	CredentialID  string
	Environment   string
	TTL           time.Duration
}
