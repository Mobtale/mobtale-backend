package models

import (
	"errors"
	"time"
)

var ErrRateLimited = errors.New("session: too many sessions created, try again later")

type RateLimitedError struct {
	RetryAfter time.Duration
}

func (e RateLimitedError) Error() string { return ErrRateLimited.Error() }

func (e RateLimitedError) Is(target error) bool { return target == ErrRateLimited }
