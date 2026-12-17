package models

type Account struct {
	ID            int64
	Type          string
	OwnerRef      string
	Currency      string
	Balance       int64
	AllowNegative bool
}
