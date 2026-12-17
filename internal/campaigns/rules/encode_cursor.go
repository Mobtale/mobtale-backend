package rules

import (
	"encoding/base64"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

// The cursor is opaque to clients: base64 of the last row's creation time and id.
func EncodeCursor(c models.PageCursor) string {
	raw := c.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + c.ID
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}
