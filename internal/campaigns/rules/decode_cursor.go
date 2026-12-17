package rules

import (
	"encoding/base64"
	"strings"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

func DecodeCursor(cursor string) (models.PageCursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return models.PageCursor{}, models.ErrInvalidListFilter
	}
	createdAt, id, found := strings.Cut(string(raw), "|")
	if !found || id == "" {
		return models.PageCursor{}, models.ErrInvalidListFilter
	}
	at, err := time.Parse(time.RFC3339Nano, createdAt)
	if err != nil {
		return models.PageCursor{}, models.ErrInvalidListFilter
	}
	return models.PageCursor{CreatedAt: at, ID: id}, nil
}
