package rules

import (
	"crypto/rand"
	"encoding/hex"
)

const idRandomBytes = 12

func NewID(prefix string) string {
	b := make([]byte, idRandomBytes)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}
