package models

// Partner is the authenticated caller creating a session, as tenancy
// resolved it from the API secret.
type Partner struct {
	PublisherID  string
	AppID        string
	CredentialID string
	Environment  string
}
