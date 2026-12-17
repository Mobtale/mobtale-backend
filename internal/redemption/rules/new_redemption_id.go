package rules

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

const idRandomBytes = 12

func NewRedemptionID() string {
	b := make([]byte, idRandomBytes)
	_, _ = rand.Read(b)
	return models.IDPrefixRedemption + hex.EncodeToString(b)
}
