package models

// AuditStart is what is known of an admin change before it runs.
type AuditStart struct {
	ActorID string
	Method  string
	// Pattern is the matched route, such as "POST /v1/admin/campaigns/{campaignId}/approve".
	Pattern   string
	RequestID string
	// PathValue reads a path value of the request by name.
	PathValue func(name string) string
}
