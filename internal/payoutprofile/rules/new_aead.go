package rules

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"
)

func newAEAD(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("payout profile key: %w", err)
	}
	return cipher.NewGCM(block)
}
