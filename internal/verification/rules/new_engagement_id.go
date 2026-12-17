package rules

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

const idRandomBytes = 12

func NewEngagementID() string {
	b := make([]byte, idRandomBytes)
	_, _ = rand.Read(b)
	return models.IDPrefixEngagement + hex.EncodeToString(b)
}
