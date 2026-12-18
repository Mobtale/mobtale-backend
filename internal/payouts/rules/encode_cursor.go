package rules

import (
	"encoding/base64"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

// The cursor is opaque to clients: base64 of the last payout's time and id.
func EncodeCursor(c models.PageCursor) string {
	raw := c.CreatedAt.UTC().Format(time.RFC3339Nano) + "|" + c.ID
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}
