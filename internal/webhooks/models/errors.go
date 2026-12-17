package models

import "errors"

var (
	ErrInvalidURL         = errors.New("url must be an https:// URL of at most 2048 characters")
	ErrInvalidEnvironment = errors.New("environment must be sandbox or live")
	ErrPublisherNotFound  = errors.New("publisher not found")
)
