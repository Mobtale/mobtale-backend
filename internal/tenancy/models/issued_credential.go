package models

// Secret is the only copy of the plaintext secret; it is never stored.
type IssuedCredential struct {
	Credential APICredential
	Secret     string
}
