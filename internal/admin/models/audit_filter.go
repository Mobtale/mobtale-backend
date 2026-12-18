package models

type AuditFilter struct {
	ActorID string
	// Before lists entries older than this id; 0 starts from the newest.
	Before int64
	Limit  int
}
