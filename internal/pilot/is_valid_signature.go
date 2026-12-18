package pilot

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
)

// IsValidSignature checks a webhook the way api/openapi.yaml tells partners
// to: hex HMAC-SHA256 of "<timestamp>.<raw body>" with the endpoint's secret.
// It is written apart from the server's signer on purpose, so a change there
// that partners would not expect makes the pilot fail.
func IsValidSignature(secret, timestamp string, body []byte, signature string) bool {
	got, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}
