package models

import (
	"errors"
	"time"
)

var ErrRateLimited = errors.New("events: too many events from this session, try again later")

// RateLimitedError says when the session may send again.
type RateLimitedError struct {
	RetryAfter time.Duration
}

func (e RateLimitedError) Error() string { return ErrRateLimited.Error() }

func (e RateLimitedError) Is(target error) bool { return target == ErrRateLimited }
