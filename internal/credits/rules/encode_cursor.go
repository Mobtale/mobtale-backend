package rules

import (
	"encoding/base64"
	"strconv"
)

// EncodeCursor hides the ledger entry id a history page ended at.
func EncodeCursor(entryID int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte("e" + strconv.FormatInt(entryID, 10)))
}
