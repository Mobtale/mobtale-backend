package models

import "errors"

var (
	ErrMissingIdempotencyKey = errors.New("ledger: idempotency key is required")
	ErrNoEntries             = errors.New("ledger: transaction has no entries")
	ErrZeroAmount            = errors.New("ledger: entry amount must not be zero")
	ErrUnbalanced            = errors.New("ledger: entries do not sum to zero")
	ErrInsufficientFunds     = errors.New("ledger: insufficient funds")
	ErrIdempotencyConflict   = errors.New("ledger: idempotency key reused with different entries")
	ErrAccountNotFound       = errors.New("ledger: account not found")
	ErrTransactionNotFound   = errors.New("ledger: no transaction has that idempotency key")
	ErrCurrencyMismatch      = errors.New("ledger: entries span more than one currency")
	ErrNonPositiveAmount     = errors.New("ledger: amount must be positive")
	ErrInvalidSplit          = errors.New("ledger: invalid engagement split")
)
