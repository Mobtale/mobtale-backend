package models

// BatchResult counts the events stored now and those already stored before,
// which a retried batch sends again.
type BatchResult struct {
	Accepted   int
	Duplicates int
}
