package rules

import (
	"encoding/base64"
	"strconv"
	"strings"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
)

// DecodeCursor reads back EncodeCursor. An empty cursor is 0: the first page.
func DecodeCursor(cursor string) (int64, error) {
	if cursor == "" {
		return 0, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || !strings.HasPrefix(string(raw), "e") {
		return 0, models.ErrInvalidCursor
	}
	id, err := strconv.ParseInt(string(raw[1:]), 10, 64)
	if err != nil || id <= 0 {
		return 0, models.ErrInvalidCursor
	}
	return id, nil
}
