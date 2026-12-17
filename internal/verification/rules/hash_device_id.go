package rules

import (
	"crypto/sha256"
	"encoding/hex"
)

// HashDeviceID is what is kept of the X-Device-Id header: enough to tell the
// same device again, nothing to identify it by.
func HashDeviceID(deviceID string) string {
	sum := sha256.Sum256([]byte(deviceID))
	return hex.EncodeToString(sum[:])
}
