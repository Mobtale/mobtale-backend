package models

type TransactionPage struct {
	Items []Transaction
	// NextCursor is empty on the last page.
	NextCursor string
}
