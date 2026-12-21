package rules

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

// An empty cursor is no cursor: the list starts at the most recently changed.
func DecodeCursor(cursor string) (*models.PageCursor, error) {
	if cursor == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, models.ErrInvalidCursor
	}
	updatedAt, id, found := strings.Cut(string(raw), "|")
	if !found || id == "" {
		return nil, models.ErrInvalidCursor
	}
	at, err := time.Parse(time.RFC3339Nano, updatedAt)
	if err != nil {
		return nil, models.ErrInvalidCursor
	}
	return &models.PageCursor{UpdatedAt: at, ID: id}, nil
}
