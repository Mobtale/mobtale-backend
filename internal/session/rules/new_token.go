package rules

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

const (
	tokenRandomBytes = 32
)

func NewToken() string {
	b := make([]byte, tokenRandomBytes)
	_, _ = rand.Read(b)
	return models.TokenPrefix + hex.EncodeToString(b)
}
