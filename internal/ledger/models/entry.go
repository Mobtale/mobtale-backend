package models

// Amount is in paise: positive credits the account, negative debits it.
type Entry struct {
	AccountID int64
	Amount    int64
}
