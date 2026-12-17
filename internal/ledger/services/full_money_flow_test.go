package services_test

import (
	"context"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/posting"
)

func TestFundEngageRedeemLeavesCorrectBalances(t *testing.T) {
	l, _ := newTestLedger(t)
	brandCash := mustAccount(t, l, models.AccountBrandCash, "brand_nykaa", true)
	budget := mustAccount(t, l, models.AccountCampaignBudget, "cmp_1", false)
	user := mustAccount(t, l, models.AccountUserCredits, "pub_coffee:user_abc", false)
	payable := mustAccount(t, l, models.AccountPublisherPayable, "pub_coffee", false)
	redeemed := mustAccount(t, l, models.AccountRedeemedCredits, "pub_coffee", false)
	revenue := mustAccount(t, l, models.AccountMobtaleRevenue, "mobtale", false)

	fund, _ := posting.FundCampaign(brandCash, budget, 50_000)
	mustPost(t, l, models.PostRequest{Kind: "campaign_funded", IdempotencyKey: "fund:cmp_1:1", Entries: fund})

	split, _ := posting.SplitEngagement(1000, 400, 5000)
	engagement, _ := posting.VerifiedEngagement(models.EngagementAccounts{
		CampaignBudget: budget, UserCredits: user, PublisherPayable: payable, MobtaleRevenue: revenue,
	}, split)
	mustPost(t, l, models.PostRequest{Kind: "engagement_verified", IdempotencyKey: "complete:eng_1", Entries: engagement})

	redeem, _ := posting.RedeemCredits(user, redeemed, 400)
	mustPost(t, l, models.PostRequest{Kind: "redemption_confirmed", IdempotencyKey: "redeem:pub_coffee:ord_1", Entries: redeem})

	want := map[int64]int64{brandCash: -50_000, budget: 49_000, user: 0, payable: 300, redeemed: 400, revenue: 300}
	for accountID, balance := range want {
		if got := mustBalance(t, l, accountID); got != balance {
			t.Errorf("account %d: balance %d, want %d", accountID, got, balance)
		}
	}
	if issues, err := l.CheckIntegrity(context.Background()); err != nil || len(issues) != 0 {
		t.Fatalf("integrity: %v %v", issues, err)
	}
}
