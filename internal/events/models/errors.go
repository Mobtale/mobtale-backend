package models

import "errors"

var (
	ErrEmptyBatch    = errors.New("events: events must hold at least one event")
	ErrBatchTooLarge = errors.New("events: too many events in one batch")
	ErrInvalidEvent  = errors.New("events: invalid event")
)
