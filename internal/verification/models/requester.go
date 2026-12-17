package models

// Requester is the SDK session and device a call acts for.
type Requester struct {
	SessionID     string
	PartnerUserID string
	PublisherID   string
	AppID         string
	Environment   string
	DeviceID      string
}
