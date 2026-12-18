package rules

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

func DecodeCursor(cursor string) (models.PageCursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return models.PageCursor{}, models.ErrInvalidCursor
	}
	createdAt, id, found := strings.Cut(string(raw), "|")
	if !found || id == "" {
		return models.PageCursor{}, models.ErrInvalidCursor
	}
	at, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return models.PageCursor{}, models.ErrInvalidCursor
	}
	return models.PageCursor{CreatedAt: at, ID: id}, nil
}
