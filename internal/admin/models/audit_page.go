package models

type AuditPage struct {
	Entries []AuditEntry
	// NextBefore is the Before for the next page; 0 on the last.
	NextBefore int64
}
