package models

// CreatedEndpoint carries the signing secret, shown to the admin when the
// endpoint is set.
type CreatedEndpoint struct {
	Endpoint Endpoint
	Secret   string
}
