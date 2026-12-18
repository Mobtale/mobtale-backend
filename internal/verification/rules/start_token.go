package rules

import (
	"encoding/base64"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// StartToken is what the SDK sends back on completion. It is the same every
// time it is computed, so a repeated start returns the original token.
func StartToken(key []byte, e models.Engagement) string {
	return base64.RawURLEncoding.EncodeToString(StartTokenMAC(key, e))
}
