package rules

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// EndpointSecret derives an endpoint's signing secret from the server's key,
// so no secret is stored. A new endpoint id gives a new secret.
func EndpointSecret(signingKey, endpointID string) string {
	mac := hmac.New(sha256.New, []byte(signingKey))
	mac.Write([]byte("webhook-endpoint:" + endpointID))
	return models.SecretPrefix + hex.EncodeToString(mac.Sum(nil))
}
