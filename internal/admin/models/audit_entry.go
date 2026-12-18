package models

import "time"

type AuditEntry struct {
	ID      int64
	ActorID string
	Method  string
	// Route is the route pattern, such as /v1/admin/campaigns/{campaignId}/approve.
	Route string
	// Target holds the route's path values, such as campaignId.
	Target    map[string]string
	RequestID string
	// Status is nil while the change runs, or if it never finished.
	Status     *int
	CreatedAt  time.Time
	FinishedAt *time.Time
}
