package rules

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

func NewSessionToken() string {
	b := make([]byte, tokenRandomBytes)
	_, _ = rand.Read(b)
	return models.SessionTokenPrefix + hex.EncodeToString(b)
}
