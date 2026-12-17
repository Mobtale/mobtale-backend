package models

import (
	"errors"
	"time"
)

var ErrRateLimited = errors.New("decisioning: too many ad requests, try again later")

// RateLimitedError says when the user may ask again.
type RateLimitedError struct {
	RetryAfter time.Duration
}

func (e RateLimitedError) Error() string { return ErrRateLimited.Error() }

func (e RateLimitedError) Is(target error) bool { return target == ErrRateLimited }
