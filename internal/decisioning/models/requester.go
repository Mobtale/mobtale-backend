package models

// Requester is the SDK session an ad request acts for.
type Requester struct {
	SessionID     string
	PartnerUserID string
	PublisherID   string
	AppID         string
	Environment   string
}
