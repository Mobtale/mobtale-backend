package models

import "errors"

var (
	ErrInvalidPartnerUserRef = errors.New("session: partnerUserRef must be 1 to 128 characters, an opaque ID and not an email")
	ErrInvalidSession        = errors.New("session: token is missing, unknown or expired")
	ErrPartnerUserNotFound   = errors.New("session: partner user not found")
)
