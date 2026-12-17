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
