package posting_test

import (
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

func TestSandboxEngagement(t *testing.T) {
	entries, err := posting.SandboxEngagement(1, 2, 400)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0] != (models.Entry{AccountID: 1, Amount: -400}) || entries[1] != (models.Entry{AccountID: 2, Amount: 400}) {
		t.Fatalf("entries %+v", entries)
	}
	if _, err := posting.SandboxEngagement(1, 2, 0); !errors.Is(err, models.ErrNonPositiveAmount) {
		t.Fatalf("zero reward: %v", err)
	}
}
