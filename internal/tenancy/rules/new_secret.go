package rules

import (
	"crypto/rand"
	"encoding/hex"
)

const secretRandomBytes = 32

// The environment is part of the secret so a leaked live key is easy to spot.
func NewSecret(environment string) string {
	b := make([]byte, secretRandomBytes)
	_, _ = rand.Read(b)
	return "mts_" + environment + "_" + hex.EncodeToString(b)
}
