package rules

import (
	"crypto/rand"
	"encoding/hex"
)

const (
	tokenPrefix      = "mtk_"
	tokenRandomBytes = 32
)

func NewToken() string {
	b := make([]byte, tokenRandomBytes)
	_, _ = rand.Read(b)
	return tokenPrefix + hex.EncodeToString(b)
}
