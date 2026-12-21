package config

import "encoding/base64"

const payoutKeyBytes = 32

// decodePayoutKey is nil and fine for an empty value, and reports false for
// anything but base64 of exactly 32 bytes.
func decodePayoutKey(encoded string) ([]byte, bool) {
	if encoded == "" {
		return nil, true
	}
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(key) != payoutKeyBytes {
		return nil, false
	}
	return key, true
}
