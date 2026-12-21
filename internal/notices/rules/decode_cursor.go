package rules

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
)

// An empty cursor is no cursor: the list starts at the newest.
func DecodeCursor(cursor string) (*models.PageCursor, error) {
	if cursor == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, models.ErrInvalidCursor
	}
	createdAt, id, found := strings.Cut(string(raw), "|")
	if !found || id == "" {
		return nil, models.ErrInvalidCursor
	}
	at, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return nil, models.ErrInvalidCursor
	}
	return &models.PageCursor{CreatedAt: at, ID: id}, nil
}
