package models

import "errors"

var (
	ErrInvalidName        = errors.New("tenancy: name must be 1 to 120 characters")
	ErrInvalidPlatform    = errors.New("tenancy: platform must be android, ios or web")
	ErrInvalidEnvironment = errors.New("tenancy: environment must be sandbox or live")
	ErrInvalidGigTypes    = errors.New("tenancy: gig types must be a non-empty list of known types")
	ErrPublisherNotFound  = errors.New("tenancy: publisher not found")
	ErrBrandNotFound      = errors.New("tenancy: brand not found")
	ErrAppNotFound        = errors.New("tenancy: app not found")
	ErrPlacementNotFound  = errors.New("tenancy: placement not found")
	ErrCredentialNotFound = errors.New("tenancy: API credential not found")
	ErrInvalidSecret      = errors.New("tenancy: API secret is unknown or revoked")
	ErrInvalidCategory    = errors.New("tenancy: category must be one of the advertising categories")
)
