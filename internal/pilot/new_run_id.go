package pilot

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

const runIDBytes = 6

func NewRunID() (string, error) {
	raw := make([]byte, runIDBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("run id: %w", err)
	}
	return hex.EncodeToString(raw), nil
}
