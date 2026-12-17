package rules

import (
	"crypto/hmac"
	"encoding/base64"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// IsSignedStartToken says whether token is e's start token, expired or not.
// A retry of a completion already decided needs only this.
func IsSignedStartToken(key []byte, token string, e models.Engagement) bool {
	mac, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return false
	}
	return hmac.Equal(mac, StartTokenMAC(key, e))
}
