package posting

import "testing"

func TestFundCampaignBalancesAndRejectsZero(t *testing.T) {
	entries, err := FundCampaign(1, 2, 50_000)
	if err != nil || sumOf(entries) != 0 {
		t.Fatalf("got %v, %v", entries, err)
	}
	if _, err := FundCampaign(1, 2, 0); err == nil {
		t.Fatal("expected error for zero amount")
	}
}

func TestRedeemCreditsBalances(t *testing.T) {
	entries, err := RedeemCredits(3, 4, 400)
	if err != nil || sumOf(entries) != 0 {
		t.Fatalf("got %v, %v", entries, err)
	}
}

func TestReverseNegatesEveryEntry(t *testing.T) {
	original, _ := FundCampaign(1, 2, 1000)
	reversed := Reverse(original)
	for i := range original {
		if reversed[i].AccountID != original[i].AccountID || reversed[i].Amount != -original[i].Amount {
			t.Fatalf("reverse mismatch: %v vs %v", reversed, original)
		}
	}
}

func TestExpireCreditsBalancesAndRejectsZero(t *testing.T) {
	entries, err := ExpireCredits(3, 5, 300)
	if err != nil || sumOf(entries) != 0 || entries[0].Amount != -300 {
		t.Fatalf("got %v, %v", entries, err)
	}
	if _, err := ExpireCredits(3, 5, 0); err == nil {
		t.Fatal("expected error for zero amount")
	}
}

func TestPayOutPublisherBalancesAndSkipsEmptyParts(t *testing.T) {
	entries, err := PayOutPublisher(5, 6, 7, 400, 800)
	if err != nil || sumOf(entries) != 0 || len(entries) != 3 || entries[2].Amount != 1200 {
		t.Fatalf("got %v, %v", entries, err)
	}
	entries, err = PayOutPublisher(5, 6, 7, 0, 300)
	if err != nil || len(entries) != 2 || entries[0].AccountID != 6 {
		t.Fatalf("payable only: %v, %v", entries, err)
	}
	for _, parts := range [][2]int64{{0, 0}, {-1, 5}, {5, -1}} {
		if _, err := PayOutPublisher(5, 6, 7, parts[0], parts[1]); err == nil {
			t.Fatalf("expected error for %v", parts)
		}
	}
}
