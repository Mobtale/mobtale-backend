package rules_test

import (
	"time"

	"errors"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	"github.com/Mobtale/mobtale-backend/internal/credits/rules"
)

func TestCreditsOf(t *testing.T) {
	if got := rules.CreditsOf(950, 100); got != 9 {
		t.Fatalf("950 paise at 100 a credit = %d, want 9", got)
	}
	if got := rules.CreditsOf(-400, 100); got != -4 {
		t.Fatalf("-400 paise = %d, want -4", got)
	}
}

func TestTransactionTypeOf(t *testing.T) {
	cases := map[string]string{
		models.LedgerKindEngagement: models.TransactionEarned, models.LedgerKindSandboxEngagement: models.TransactionEarned,
		models.LedgerKindRedeem: models.TransactionRedeemed, models.LedgerKindReversal: models.TransactionReversed,
		models.LedgerKindExpiry: models.TransactionExpired,
	}
	for kind, want := range cases {
		if got, ok := rules.TransactionTypeOf(kind); !ok || got != want {
			t.Errorf("%s = %q %v, want %q", kind, got, ok, want)
		}
	}
	if _, ok := rules.TransactionTypeOf("fund_campaign"); ok {
		t.Error("fund_campaign should not show in wallet history")
	}
}

func TestEngagementKey(t *testing.T) {
	if got := rules.EngagementKey("eng_1"); got != "engagement:eng_1" {
		t.Fatalf("got %q", got)
	}
}

func TestCursorRoundTrip(t *testing.T) {
	id, err := rules.DecodeCursor(rules.EncodeCursor(42))
	if err != nil || id != 42 {
		t.Fatalf("got %d, %v", id, err)
	}
	if id, err := rules.DecodeCursor(""); err != nil || id != 0 {
		t.Fatalf("empty: %d, %v", id, err)
	}
	for _, bad := range []string{"!!", "eA", rules.EncodeCursor(0), "ZjQy"} {
		if _, err := rules.DecodeCursor(bad); !errors.Is(err, models.ErrInvalidCursor) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestPageSize(t *testing.T) {
	s := models.Settings{PageSizeDefault: 20, PageSizeMax: 100}
	for limit, want := range map[int]int{0: 20, 5: 5, 100: 100, 500: 100} {
		if got, err := rules.PageSize(limit, s); err != nil || got != want {
			t.Errorf("limit %d = %d, %v; want %d", limit, got, err, want)
		}
	}
	if _, err := rules.PageSize(-1, s); !errors.Is(err, models.ErrInvalidLimit) {
		t.Errorf("negative limit: %v", err)
	}
}

func TestTransactionOf(t *testing.T) {
	now := time.Now()
	e := ledgermodels.HistoryEntry{EntryID: 7, Kind: models.LedgerKindEngagement, Amount: 1500,
		Metadata: map[string]any{models.MetadataBrandName: "Acme"}, CreatedAt: now}
	tx, ok := rules.TransactionOf(e, 100)
	if !ok || tx.ID != "ctx_7" || tx.Type != models.TransactionEarned || tx.AmountCredits != 15 || tx.BrandName != "Acme" || !tx.CreatedAt.Equal(now) {
		t.Fatalf("got %+v %v", tx, ok)
	}
	if _, ok := rules.TransactionOf(ledgermodels.HistoryEntry{Kind: "fund_campaign"}, 100); ok {
		t.Fatal("fund_campaign should be left out")
	}
}

func TestRedemptionKeyIsPerRedemption(t *testing.T) {
	if rules.RedemptionKey("rdm_1") != "redemption:rdm_1" || rules.RedemptionKey("rdm_1") == rules.RedemptionKey("rdm_2") {
		t.Fatal("redemption keys must be stable and distinct")
	}
}

func TestExpirablePaiseUsesOldestCreditsFirst(t *testing.T) {
	cases := []struct {
		name                                  string
		earnedBefore, debited, reserved, want int64
	}{
		{"nothing spent", 1000, 0, 0, 1000},
		{"spends come out of old credits", 1000, 600, 0, 400},
		{"reservations hold old credits", 1000, 600, 300, 100},
		{"everything old already gone", 1000, 1500, 0, 0},
		{"partial credit rounds down", 1050, 0, 0, 1000},
	}
	for _, c := range cases {
		if got := rules.ExpirablePaise(c.earnedBefore, c.debited, c.reserved, 100); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestExpiryKeyChangesWithEachExpiry(t *testing.T) {
	if rules.ExpiryKey(7, 0) == rules.ExpiryKey(7, 500) || rules.ExpiryKey(7, 0) == rules.ExpiryKey(8, 0) {
		t.Fatal("expiry keys must differ by wallet and by what has left it")
	}
}

func TestReversalKeyNamesTheOriginal(t *testing.T) {
	if got := rules.ReversalKey(rules.EngagementKey("eng_1")); got != "reverse:engagement:eng_1" {
		t.Fatalf("ReversalKey = %q", got)
	}
}

func TestHasAvailableLeavesReservedCreditsAlone(t *testing.T) {
	if !rules.HasAvailable(1000, 200, 800) {
		t.Error("1000 with 200 reserved should cover 800")
	}
	if rules.HasAvailable(1000, 300, 800) {
		t.Error("1000 with 300 reserved should not cover 800")
	}
}

func TestPaidToSumsOneAccount(t *testing.T) {
	entries := []ledgermodels.Entry{{AccountID: 1, Amount: -900}, {AccountID: 2, Amount: 500}, {AccountID: 3, Amount: 400}}
	if got := rules.PaidTo(entries, 2); got != 500 {
		t.Errorf("PaidTo(2) = %d, want 500", got)
	}
	if got := rules.PaidTo(entries, 1); got != -900 {
		t.Errorf("PaidTo(1) = %d, want -900", got)
	}
	if got := rules.PaidTo(entries, 9); got != 0 {
		t.Errorf("PaidTo(9) = %d, want 0", got)
	}
}
