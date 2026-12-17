package models

// SessionIdentity is who an SDK request acts for once its token is checked.
type SessionIdentity struct {
	SessionID     string
	PartnerUserID string
	PublisherID   string
	AppID         string
	Environment   string
}
