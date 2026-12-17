package rules

import (
	"crypto/sha256"
	"encoding/hex"
)

// Tokens are 256-bit random values, so a fast hash is enough.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
