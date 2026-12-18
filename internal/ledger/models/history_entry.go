package models

import "time"

// HistoryEntry is one entry on one account, with the transaction it belongs to.
type HistoryEntry struct {
	EntryID       int64
	TransactionID int64
	Kind          string
	Amount        int64
	Metadata      map[string]any
	CreatedAt     time.Time
}
