package rules

import (
	"crypto/rand"
	"encoding/hex"
)

const idRandomBytes = 12

// newID is prefix followed by random hex.
func newID(prefix string) string {
	b := make([]byte, idRandomBytes)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}
