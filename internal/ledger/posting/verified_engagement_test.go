package posting

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

var testEngagementAccounts = models.EngagementAccounts{CampaignBudget: 1, UserCredits: 2, PublisherPayable: 3, MobtaleRevenue: 4}

func TestVerifiedEngagementBalances(t *testing.T) {
	split, _ := SplitEngagement(1000, 400, 5000)
	entries, err := VerifiedEngagement(testEngagementAccounts, split)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 || sumOf(entries) != 0 {
		t.Fatalf("unexpected entries %v", entries)
	}
}

func TestVerifiedEngagementSkipsZeroParts(t *testing.T) {
	split, _ := SplitEngagement(1000, 0, 0)
	entries, err := VerifiedEngagement(testEngagementAccounts, split)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || sumOf(entries) != 0 {
		t.Fatalf("unexpected entries %v", entries)
	}
}

func TestVerifiedEngagementRejectsSplitThatDoesNotAddUp(t *testing.T) {
	broken := models.EngagementSplit{PricePaise: 1000, UserCredits: 400, PublisherShare: 300, MobtaleShare: 299}
	if _, err := VerifiedEngagement(testEngagementAccounts, broken); err == nil {
		t.Fatal("expected error")
	}
}
