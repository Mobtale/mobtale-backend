package rules

import (
	"crypto/sha256"
	"crypto/subtle"
)

// Comparing digests keeps the comparison constant-time even when lengths
// differ. An empty configured token matches nothing.
func IsBootstrapToken(given, configured string) bool {
	if configured == "" {
		return false
	}
	got, want := sha256.Sum256([]byte(given)), sha256.Sum256([]byte(configured))
	return subtle.ConstantTimeCompare(got[:], want[:]) == 1
}
