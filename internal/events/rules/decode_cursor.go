package rules

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func DecodeCursor(cursor string) (models.PageCursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return models.PageCursor{}, models.ErrInvalidTransactionFilter
	}
	at, id, found := strings.Cut(string(raw), "|")
	if !found || id == "" {
		return models.PageCursor{}, models.ErrInvalidTransactionFilter
	}
	parsed, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return models.PageCursor{}, models.ErrInvalidTransactionFilter
	}
	return models.PageCursor{At: parsed, ID: id}, nil
}
