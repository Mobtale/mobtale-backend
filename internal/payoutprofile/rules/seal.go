package rules

import (
	"crypto/rand"
	"fmt"
)

// Seal encrypts plain with AES-256-GCM under key, bound to label so a sealed
// value can't be moved to another publisher or field. The nonce leads the
// result.
func Seal(key []byte, plain, label string) ([]byte, error) {
	aead, err := newAEAD(key)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("nonce: %w", err)
	}
	return aead.Seal(nonce, nonce, []byte(plain), []byte(label)), nil
}
