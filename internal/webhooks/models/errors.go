package models

import "errors"

var (
	ErrInvalidURL         = errors.New("url must be an https:// URL of at most 2048 characters")
	ErrPrivateURL         = errors.New("url must point at a public address, not localhost, a private network or a cloud metadata service")
	ErrInvalidEnvironment = errors.New("environment must be sandbox or live")
	ErrPublisherNotFound  = errors.New("publisher not found")
)
