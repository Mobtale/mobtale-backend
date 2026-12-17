package models

// Outgoing is one signed POST to an endpoint.
type Outgoing struct {
	URL     string
	Body    []byte
	Headers map[string]string
}
