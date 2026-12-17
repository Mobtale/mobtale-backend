package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

func TestSpendRedemptionTakesCreditsOnceAndNeverOverdraws(t *testing.T) {
	c, l, pool := newTestCredits(t, nil)
	ctx := context.Background()
	if paise, err := c.BalancePaise(ctx, "pu_1"); err != nil || paise != 0 {
		t.Fatalf("empty wallet %d, %v", paise, err)
	}
	budget := fundedBudget(t, l, "cmp_1", 10_000)
	if _, err := issue(t, c, pool, models.EngagementPayment{
		EngagementID: "eng_1", CampaignID: "cmp_1", BrandName: "Acme", BudgetAccountID: budget,
		PartnerUserID: "pu_1", PublisherID: "pub_1", Environment: "live", PricePaise: 2000, RewardCredits: 5,
	}); err != nil {
		t.Fatal(err)
	}
	spend := func(s models.RedemptionSpend) error {
		return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return c.SpendRedemption(ctx, tx, s) })
	}
	s := models.RedemptionSpend{RedemptionID: "rdm_1", PartnerUserID: "pu_1", PublisherID: "pub_1", OrderRef: "order-9", AmountPaise: 300}
	for i := 0; i < 2; i++ {
		if err := spend(s); err != nil {
			t.Fatalf("try %d: %v", i, err)
		}
	}
	if paise, err := c.BalancePaise(ctx, "pu_1"); err != nil || paise != 200 {
		t.Fatalf("after spending 300 of 500 once: %d, %v", paise, err)
	}
	redeemed, err := l.FindAccount(ctx, ledgermodels.AccountRedeemedCredits, "pub_1")
	if err != nil || redeemed.Balance != 300 {
		t.Fatalf("redeemed %+v, %v", redeemed, err)
	}
	if err := spend(models.RedemptionSpend{RedemptionID: "rdm_2", PartnerUserID: "pu_1", PublisherID: "pub_1", OrderRef: "order-10", AmountPaise: 300}); !errors.Is(err, models.ErrInsufficientCredits) {
		t.Fatalf("overdraw: %v", err)
	}
	page, err := c.Transactions(ctx, "pu_1", "", 10)
	if err != nil || len(page.Items) != 2 || page.Items[0].Type != "redeemed" || page.Items[0].AmountCredits != -3 || page.Items[0].OrderRef != "order-9" {
		t.Fatalf("history %+v, %v", page, err)
	}
}
