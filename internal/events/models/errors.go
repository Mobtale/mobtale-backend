package models

import "errors"

var (
	ErrEmptyBatch    = errors.New("events: events must hold at least one event")
	ErrBatchTooLarge = errors.New("events: too many events in one batch")
	ErrInvalidEvent  = errors.New("events: invalid event")

	ErrInvalidSummaryRange = errors.New("events: from and to must be dates as YYYY-MM-DD, with from not after to")
	ErrSummaryRangeTooLong = errors.New("events: the date range is longer than the server allows")
	ErrInvalidEnvironment  = errors.New("events: environment must be sandbox or live")

	ErrInvalidTransactionFilter = errors.New("events: status must be one this list knows, limit a whole number of 1 or more, and the cursor one from a previous page")
)
