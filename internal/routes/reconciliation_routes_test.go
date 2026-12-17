package routes_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/app"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	reconciliationmodels "github.com/Mobtale/mobtale-backend/internal/reconciliation/models"
)

// reconcile runs every check over the last hour and groups issues by ref.
func (s *testServer) reconcile() map[string]reconciliationmodels.Issue {
	s.t.Helper()
	r := app.NewReconciliation(s.pool, config.Config{
		Credits: config.Credits{ValuePaise: testCreditValuePaise},
		Worker:  config.Worker{ReconciliationLookback: time.Hour, ReconciliationMaxIssues: 10000},
	})
	issues, err := r.Run(context.Background(), time.Now())
	if err != nil {
		s.t.Fatal(err)
	}
	byRef := map[string]reconciliationmodels.Issue{}
	for _, i := range issues {
		byRef[i.Ref] = i
	}
	return byRef
}

func (s *testServer) exec(sql string, args ...any) {
	s.t.Helper()
	if _, err := s.pool.Exec(context.Background(), sql, args...); err != nil {
		s.t.Fatal(err)
	}
}

func (s *testServer) queryString(sql string, args ...any) string {
	s.t.Helper()
	var v string
	if err := s.pool.QueryRow(context.Background(), sql, args...).Scan(&v); err != nil {
		s.t.Fatal(err)
	}
	return v
}

// ghostPosting posts straight to the ledger, the way a bug would, moving
// amount into a fresh wallet and, when out is set, back out of it.
func (s *testServer) ghostPosting(kind, key string, amount int64, out bool) int64 {
	s.t.Helper()
	ctx := context.Background()
	l := ledgerservices.NewLedger(s.pool)
	suffix := time.Now().UnixNano()
	funding, err := l.EnsureAccount(ctx, ledgermodels.AccountSandboxFunding, fmt.Sprint("pub_ghost_", suffix), "", true)
	if err != nil {
		s.t.Fatal(err)
	}
	wallet, err := l.EnsureAccount(ctx, ledgermodels.AccountUserCredits, fmt.Sprint("pu_ghost_", suffix), "", false)
	if err != nil {
		s.t.Fatal(err)
	}
	entries := []ledgermodels.Entry{{AccountID: funding.ID, Amount: -amount}, {AccountID: wallet.ID, Amount: amount}}
	if out {
		if _, err := l.Post(ctx, ledgermodels.PostRequest{Kind: "ghost_seed", IdempotencyKey: fmt.Sprint("ghost-seed:", suffix), Entries: entries}); err != nil {
			s.t.Fatal(err)
		}
		entries = []ledgermodels.Entry{{AccountID: wallet.ID, Amount: -amount}, {AccountID: funding.ID, Amount: amount}}
	}
	res, err := l.Post(ctx, ledgermodels.PostRequest{Kind: kind, IdempotencyKey: key, Entries: entries})
	if err != nil {
		s.t.Fatal(err)
	}
	return res.TransactionID
}

func TestReconciliationAgreesWithRealFlows(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustEarn(10)
	id := s.reserve(targets.secret, "user-42", "order-1", "4").Body["redemptionId"].(string)
	if res := s.do(http.MethodPost, "/v1/redemptions/"+id+"/confirm", targets.secret, ""); res.Status != http.StatusOK {
		t.Fatalf("confirm: %d %v", res.Status, res.Body)
	}
	engagementID := s.queryString(`SELECT id FROM engagements WHERE publisher_id = $1`, targets.publisherID)

	issues := s.reconcile()
	for _, ref := range []string{engagementID, id} {
		if issue, ok := issues[ref]; ok {
			t.Fatalf("real flow flagged: %+v", issue)
		}
	}
}

func TestReconciliationFlagsEachKindOfDisagreement(t *testing.T) {
	s := newTestServer(t, testAdminToken)
	targets := s.mustAdTargets()
	s.mustServingCampaign(targets.brandID, targets.placementID, 2000, 3)
	var engagementIDs []string
	for _, ref := range []string{"user-42", "user-43"} {
		token := s.mustSession(targets.secret, ref)
		gig := s.mustGig(token, targets.placementID)
		engagementID, _ := s.mustStart(token, gig.deliveryID)
		s.exec(`UPDATE engagements SET status = 'verified', completed_at = now(), credits_earned = 4, balance_credits_after = 4 WHERE id = $1`, engagementID)
		engagementIDs = append(engagementIDs, engagementID)
	}
	unpaid, underpaid := engagementIDs[0], engagementIDs[1]
	s.ghostPosting("engagement", "engagement:"+underpaid, 300, false)
	ghostPayment := s.ghostPosting("engagement", fmt.Sprint("engagement:eng_ghost_", time.Now().UnixNano()), 100, false)

	userID := s.queryString(`SELECT id FROM partner_users WHERE publisher_id = $1 AND partner_user_ref = 'user-42'`, targets.publisherID)
	newRedemption := func(order string, amountPaise int64) string {
		rid := fmt.Sprint("rdm_recon_", time.Now().UnixNano())
		s.exec(`INSERT INTO redemptions (id, publisher_id, environment, partner_user_id, order_ref, amount_credits, amount_paise, status, created_at, expires_at, decided_at)
		        VALUES ($1, $2, 'live', $3, $4, $5, $6, 'confirmed', now(), now() + interval '15 minutes', now())`,
			rid, targets.publisherID, userID, order, amountPaise/testCreditValuePaise, amountPaise)
		return rid
	}
	unspent := newRedemption("order-unspent", 500)
	overspent := newRedemption("order-mismatch", 500)
	s.ghostPosting("redeem_credits", "redemption:"+overspent, 300, true)
	ghostSpend := s.ghostPosting("redeem_credits", fmt.Sprint("redemption:rdm_ghost_", time.Now().UnixNano()), 200, true)

	issues := s.reconcile()
	want := map[string]string{
		unpaid:                   reconciliationmodels.CheckUnpaidEngagement,
		underpaid:                reconciliationmodels.CheckRewardMismatch,
		fmt.Sprint(ghostPayment): reconciliationmodels.CheckPaymentWithoutEngagement,
		unspent:                  reconciliationmodels.CheckUnspentRedemption,
		overspent:                reconciliationmodels.CheckSpendMismatch,
		fmt.Sprint(ghostSpend):   reconciliationmodels.CheckSpendWithoutRedemption,
	}
	for ref, check := range want {
		if issues[ref].Check != check {
			t.Errorf("%s: got %+v, want %s", ref, issues[ref], check)
		}
	}
	if d := issues[underpaid].Detail; d != "credited 300 paise for 4 credits" {
		t.Errorf("reward mismatch detail %q", d)
	}
}
