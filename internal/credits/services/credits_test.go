package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	"github.com/Mobtale/mobtale-backend/internal/credits/services"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

func issue(t *testing.T, c *services.Credits, pool *pgxpool.Pool, p models.EngagementPayment) (models.Issued, error) {
	t.Helper()
	var issued models.Issued
	err := pgx.BeginFunc(context.Background(), pool, func(tx pgx.Tx) error {
		var err error
		issued, err = c.IssueForEngagement(context.Background(), tx, p)
		return err
	})
	return issued, err
}

func TestALiveEngagementSplitsItsPriceOnce(t *testing.T) {
	c, l, pool := newTestCredits(t, nil)
	ctx := context.Background()
	budget := fundedBudget(t, l, "cmp_1", 10_000)
	p := models.EngagementPayment{
		EngagementID: "eng_1", CampaignID: "cmp_1", BrandName: "Acme", BudgetAccountID: budget,
		PartnerUserID: "pu_1", PublisherID: "pub_1", Environment: "live", PricePaise: 2000, RewardCredits: 5,
	}
	for i := 0; i < 2; i++ {
		issued, err := issue(t, c, pool, p)
		if err != nil {
			t.Fatal(err)
		}
		if issued.CreditsEarned != 5 || issued.AvailableCredits != 5 {
			t.Fatalf("try %d: %+v", i, issued)
		}
	}
	// 2000 price: 500 to the user, then half of the 1500 left to the publisher.
	want := map[string]int64{ledgermodels.AccountCampaignBudget: 8000, ledgermodels.AccountPublisherPayable: 750, ledgermodels.AccountMobtaleRevenue: 750, ledgermodels.AccountUserCredits: 500}
	owners := map[string]string{ledgermodels.AccountCampaignBudget: "cmp_1", ledgermodels.AccountPublisherPayable: "pub_1", ledgermodels.AccountMobtaleRevenue: models.MobtaleOwnerRef, ledgermodels.AccountUserCredits: "pu_1"}
	for accountType, amount := range want {
		a, err := l.FindAccount(ctx, accountType, owners[accountType])
		if err != nil || a.Balance != amount {
			t.Errorf("%s = %+v, %v; want %d", accountType, a, err, amount)
		}
	}
}

func TestASandboxEngagementChargesNoBrand(t *testing.T) {
	c, l, pool := newTestCredits(t, nil)
	ctx := context.Background()
	budget := fundedBudget(t, l, "cmp_1", 10_000)
	_, err := issue(t, c, pool, models.EngagementPayment{
		EngagementID: "eng_s", CampaignID: "cmp_1", BudgetAccountID: budget,
		PartnerUserID: "pu_s", PublisherID: "pub_1", Environment: "sandbox", PricePaise: 2000, RewardCredits: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := l.Balance(ctx, budget); b != 10_000 {
		t.Fatalf("budget charged: %d", b)
	}
	funding, err := l.FindAccount(ctx, ledgermodels.AccountSandboxFunding, "pub_1")
	if err != nil || funding.Balance != -300 {
		t.Fatalf("sandbox funding %+v, %v", funding, err)
	}
}

func TestAnEmptyBudgetCannotPay(t *testing.T) {
	c, l, pool := newTestCredits(t, nil)
	budget := fundedBudget(t, l, "cmp_1", 1000)
	_, err := issue(t, c, pool, models.EngagementPayment{
		EngagementID: "eng_1", CampaignID: "cmp_1", BudgetAccountID: budget,
		PartnerUserID: "pu_1", PublisherID: "pub_1", Environment: "live", PricePaise: 2000, RewardCredits: 5,
	})
	if !errors.Is(err, models.ErrBudgetExhausted) {
		t.Fatalf("got %v", err)
	}
}

func TestBalanceAndHistory(t *testing.T) {
	c, l, pool := newTestCredits(t, fixedReservations(200))
	ctx := context.Background()
	now := time.Now()

	empty, err := c.Balance(ctx, "pu_new", now)
	if err != nil || empty.BalanceCredits != 0 {
		t.Fatalf("new user %+v, %v", empty, err)
	}
	if _, err := l.FindAccount(ctx, ledgermodels.AccountUserCredits, "pu_new"); !errors.Is(err, ledgermodels.ErrAccountNotFound) {
		t.Fatal("reading a balance created a wallet")
	}
	page, err := c.Transactions(ctx, "pu_new", "", 0)
	if err != nil || len(page.Items) != 0 || page.NextCursor != "" {
		t.Fatalf("new user history %+v, %v", page, err)
	}

	budget := fundedBudget(t, l, "cmp_1", 100_000)
	for i, id := range []string{"eng_1", "eng_2", "eng_3"} {
		if _, err := issue(t, c, pool, models.EngagementPayment{
			EngagementID: id, CampaignID: "cmp_1", BrandName: "Acme", BudgetAccountID: budget,
			PartnerUserID: "pu_1", PublisherID: "pub_1", Environment: "live", PricePaise: 2000, RewardCredits: int64(i + 1),
		}); err != nil {
			t.Fatal(err)
		}
	}
	b, err := c.Balance(ctx, "pu_1", now)
	if err != nil || b.BalanceCredits != 6 || b.ReservedCredits != 2 || b.AvailableCredits != 4 {
		t.Fatalf("balance %+v, %v", b, err)
	}
	first, err := c.Transactions(ctx, "pu_1", "", 2)
	if err != nil || len(first.Items) != 2 || first.Items[0].AmountCredits != 3 || first.Items[0].BrandName != "Acme" || first.NextCursor == "" {
		t.Fatalf("first page %+v, %v", first, err)
	}
	rest, err := c.Transactions(ctx, "pu_1", first.NextCursor, 2)
	if err != nil || len(rest.Items) != 1 || rest.Items[0].AmountCredits != 1 || rest.NextCursor != "" {
		t.Fatalf("last page %+v, %v", rest, err)
	}
	if _, err := c.Transactions(ctx, "pu_1", "nope!", 2); !errors.Is(err, models.ErrInvalidCursor) {
		t.Fatalf("bad cursor: %v", err)
	}
}
