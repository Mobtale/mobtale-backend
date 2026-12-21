package rules

import (
	"encoding/base64"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func EncodeCursor(c models.PageCursor) string {
	raw := c.At.UTC().Format(time.RFC3339Nano) + "|" + c.ID
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}
