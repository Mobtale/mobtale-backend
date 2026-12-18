package rules

import (
	"crypto/sha256"
	"encoding/hex"
)

// A plain SHA-256 is enough: tokens are 32 random bytes, not passwords.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
