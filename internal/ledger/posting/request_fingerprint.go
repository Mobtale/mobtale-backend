package posting

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"
	"strings"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// Order-independent, so a retried request matches; any change in kind or amounts does not.
func RequestFingerprint(kind string, entries []models.Entry) string {
	parts := make([]string, 0, len(entries))
	for _, e := range entries {
		parts = append(parts, strconv.FormatInt(e.AccountID, 10)+":"+strconv.FormatInt(e.Amount, 10))
	}
	sort.Strings(parts)
	sum := sha256.Sum256([]byte(kind + "|" + strings.Join(parts, ",")))
	return hex.EncodeToString(sum[:])
}
