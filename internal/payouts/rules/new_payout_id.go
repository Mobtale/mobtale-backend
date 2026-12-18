package rules

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

const idRandomBytes = 12

func NewPayoutID() string {
	b := make([]byte, idRandomBytes)
	_, _ = rand.Read(b)
	return models.IDPrefixPayout + hex.EncodeToString(b)
}
