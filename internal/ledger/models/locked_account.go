package models

type LockedAccount struct {
	Currency      string
	Balance       int64
	AllowNegative bool
}
