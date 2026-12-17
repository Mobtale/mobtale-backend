package posting

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

func TestRequestFingerprintIgnoresOrderButNotContent(t *testing.T) {
	base := RequestFingerprint("k", []models.Entry{{AccountID: 1, Amount: -100}, {AccountID: 2, Amount: 100}})
	reordered := RequestFingerprint("k", []models.Entry{{AccountID: 2, Amount: 100}, {AccountID: 1, Amount: -100}})
	otherAmount := RequestFingerprint("k", []models.Entry{{AccountID: 1, Amount: -101}, {AccountID: 2, Amount: 101}})
	otherKind := RequestFingerprint("other", []models.Entry{{AccountID: 1, Amount: -100}, {AccountID: 2, Amount: 100}})

	if base != reordered {
		t.Fatal("fingerprint must not depend on entry order")
	}
	if base == otherAmount || base == otherKind {
		t.Fatal("fingerprint must change with amounts or kind")
	}
}
