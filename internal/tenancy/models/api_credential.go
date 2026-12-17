package models

import "time"

type APICredential struct {
	ID           string
	AppID        string
	Environment  string
	SecretPrefix string
	CreatedAt    time.Time
	RevokedAt    *time.Time
}
