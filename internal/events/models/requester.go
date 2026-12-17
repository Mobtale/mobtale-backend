package models

// Requester is the SDK session and client a batch of events comes from.
type Requester struct {
	SessionID     string
	PartnerUserID string
	PublisherID   string
	AppID         string
	Environment   string
	SDKVersion    string
	Platform      string
}
