package services_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

func (f fixture) reserve(t *testing.T, ref, order string, credits int64, now time.Time) (models.Reserved, error) {
	t.Helper()
	return f.redemptions.Reserve(context.Background(), testCaller, models.ReserveRequest{PartnerUserRef: ref, OrderRef: order, AmountCredits: credits}, now)
}

func TestReserveHoldsOnlyAvailableCreditsAndIsIdempotentByOrder(t *testing.T) {
	f := newFixture(t, 1000)
	ctx := context.Background()
	now := time.Now()

	first, err := f.reserve(t, "alice", "order-1", 6, now)
	if err != nil || !first.Created || first.Redemption.AmountPaise != 600 || first.Redemption.Status != models.StatusReserved {
		t.Fatalf("first reserve %+v, %v", first, err)
	}
	if !first.Redemption.ExpiresAt.Equal(first.Redemption.CreatedAt.Add(testSettings.TTL)) {
		t.Fatalf("expires %v, created %v", first.Redemption.ExpiresAt, first.Redemption.CreatedAt)
	}
	again, err := f.reserve(t, "alice", "order-1", 6, now)
	if err != nil || again.Created || again.Redemption.ID != first.Redemption.ID {
		t.Fatalf("same order again %+v, %v", again, err)
	}
	if _, err := f.reserve(t, "alice", "order-1", 7, now); !errors.Is(err, models.ErrIdempotencyConflict) {
		t.Fatalf("same order, other amount: %v", err)
	}
	if _, err := f.reserve(t, "bob", "order-1", 6, now); !errors.Is(err, models.ErrIdempotencyConflict) {
		t.Fatalf("same order, other user: %v", err)
	}
	if _, err := f.reserve(t, "stranger", "order-1", 6, now); !errors.Is(err, models.ErrIdempotencyConflict) {
		t.Fatalf("same order, unknown user: %v", err)
	}
	// 600 of 1000 is held, so 500 more does not fit but 400 does.
	if _, err := f.reserve(t, "alice", "order-2", 5, now); !errors.Is(err, models.ErrInsufficientCredits) {
		t.Fatalf("over the available balance: %v", err)
	}
	if _, err := f.reserve(t, "alice", "order-2", 4, now); err != nil {
		t.Fatalf("within the available balance: %v", err)
	}
	if held, err := f.redemptions.ReservedPaise(ctx, "pu_alice", now); err != nil || held != 1000 {
		t.Fatalf("held %d, %v", held, err)
	}
	if held, err := f.redemptions.ReservedPaise(ctx, "pu_alice", now.Add(testSettings.TTL)); err != nil || held != 0 {
		t.Fatalf("held after expiry %d, %v", held, err)
	}
	if _, err := f.reserve(t, "stranger", "order-3", 1, now); !errors.Is(err, models.ErrInsufficientCredits) {
		t.Fatalf("unknown user: %v", err)
	}
	if _, err := f.reserve(t, "bad@ref", "order-3", 1, now); !errors.Is(err, models.ErrInvalidPartnerUserRef) {
		t.Fatalf("bad ref: %v", err)
	}
	if _, err := f.reserve(t, "alice", "", 1, now); !errors.Is(err, models.ErrInvalidOrderRef) {
		t.Fatalf("no order: %v", err)
	}
}

func TestConcurrentReservationsNeverHoldMoreThanTheWallet(t *testing.T) {
	f := newFixture(t, 1000)
	now := time.Now()
	var wg sync.WaitGroup
	var mu sync.Mutex
	won := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := f.redemptions.Reserve(context.Background(), testCaller, models.ReserveRequest{
				PartnerUserRef: "alice", OrderRef: "race-" + string(rune('a'+i)), AmountCredits: 4,
			}, now)
			if err == nil {
				mu.Lock()
				won++
				mu.Unlock()
			} else if !errors.Is(err, models.ErrInsufficientCredits) {
				t.Errorf("reserve %d: %v", i, err)
			}
		}(i)
	}
	wg.Wait()
	if won != 2 {
		t.Fatalf("%d reservations of 400 fit in a wallet of 1000, want 2", won)
	}
}

func TestConfirmSpendsOnceAndCancelReleases(t *testing.T) {
	f := newFixture(t, 1000)
	ctx := context.Background()
	now := time.Now()
	r, err := f.reserve(t, "alice", "order-1", 6, now)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		confirmed, err := f.redemptions.Confirm(ctx, testCaller, r.Redemption.ID, nil, now)
		if err != nil || confirmed.Status != models.StatusConfirmed || confirmed.DecidedAt == nil {
			t.Fatalf("confirm %d: %+v, %v", i, confirmed, err)
		}
	}
	if f.wallet.balances["pu_alice"] != 400 {
		t.Fatalf("wallet %d after one confirm of 600", f.wallet.balances["pu_alice"])
	}
	if len(f.notices.redeemed) != 1 || f.notices.redeemed[0] != r.Redemption.ID {
		t.Fatalf("reported %v, want the redemption once", f.notices.redeemed)
	}
	if held, _ := f.redemptions.ReservedPaise(ctx, "pu_alice", now); held != 0 {
		t.Fatalf("a confirmed redemption still holds %d", held)
	}
	if _, err := f.redemptions.Cancel(ctx, testCaller, r.Redemption.ID, now); !errors.Is(err, models.ErrNotReserved) {
		t.Fatalf("cancel after confirm: %v", err)
	}

	other, err := f.reserve(t, "alice", "order-2", 4, now)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		cancelled, err := f.redemptions.Cancel(ctx, testCaller, other.Redemption.ID, now)
		if err != nil || cancelled.Status != models.StatusCancelled {
			t.Fatalf("cancel %d: %+v, %v", i, cancelled, err)
		}
	}
	if _, err := f.redemptions.Confirm(ctx, testCaller, other.Redemption.ID, nil, now); !errors.Is(err, models.ErrNotReserved) {
		t.Fatalf("confirm after cancel: %v", err)
	}
	if f.wallet.balances["pu_alice"] != 400 {
		t.Fatalf("a cancel spent credits: %d", f.wallet.balances["pu_alice"])
	}
}

func TestConfirmKeepsTheFirstOrderTotal(t *testing.T) {
	f := newFixture(t, 1000)
	ctx := context.Background()
	now := time.Now()
	r, err := f.reserve(t, "alice", "order-total", 3, now)
	if err != nil {
		t.Fatal(err)
	}
	zero, tooBig := int64(0), int64(10_000_000_000_001)
	for _, bad := range []*int64{&zero, &tooBig} {
		if _, err := f.redemptions.Confirm(ctx, testCaller, r.Redemption.ID, bad, now); !errors.Is(err, models.ErrInvalidOrderTotal) {
			t.Fatalf("total %d: %v", *bad, err)
		}
	}
	first, second := int64(125000), int64(1)
	for i, total := range []*int64{&first, &second, nil} {
		confirmed, err := f.redemptions.Confirm(ctx, testCaller, r.Redemption.ID, total, now)
		if err != nil || confirmed.OrderTotalPaise == nil || *confirmed.OrderTotalPaise != first {
			t.Fatalf("confirm %d: %+v, %v", i, confirmed, err)
		}
	}
	if f.wallet.balances["pu_alice"] != 700 {
		t.Fatalf("wallet %d after one confirm of 300", f.wallet.balances["pu_alice"])
	}
}

func TestExpiredReservationsCannotBeConfirmed(t *testing.T) {
	f := newFixture(t, 1000)
	ctx := context.Background()
	now := time.Now()
	r, err := f.reserve(t, "alice", "order-1", 6, now)
	if err != nil {
		t.Fatal(err)
	}
	later := now.Add(testSettings.TTL + time.Second)
	if _, err := f.redemptions.Confirm(ctx, testCaller, r.Redemption.ID, nil, later); !errors.Is(err, models.ErrNotReserved) {
		t.Fatalf("confirm after expiry: %v", err)
	}
	var stored string
	if err := f.pool.QueryRow(ctx, `SELECT status FROM redemptions WHERE id = $1`, r.Redemption.ID).Scan(&stored); err != nil || stored != models.StatusExpired {
		t.Fatalf("stored %q, %v; the refused confirm should record the expiry", stored, err)
	}
	cancelled, err := f.redemptions.Cancel(ctx, testCaller, r.Redemption.ID, later)
	if err != nil || cancelled.Status != models.StatusExpired {
		t.Fatalf("cancel of an expired redemption: %+v, %v", cancelled, err)
	}
	if f.wallet.balances["pu_alice"] != 1000 {
		t.Fatal("an expired redemption spent credits")
	}
	again, err := f.reserve(t, "alice", "order-1", 6, later)
	if err != nil || again.Created || again.Redemption.Status != models.StatusExpired {
		t.Fatalf("reserving an expired order again: %+v, %v", again, err)
	}
}

func TestTheWorkerMarksDueReservationsExpired(t *testing.T) {
	f := newFixture(t, 1000)
	ctx := context.Background()
	now := time.Now()
	for _, order := range []string{"order-1", "order-2"} {
		if _, err := f.reserve(t, "alice", order, 1, now); err != nil {
			t.Fatal(err)
		}
	}
	// Other tests share the table, so count only this publisher's rows.
	open := func() int {
		var n int
		if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM redemptions WHERE publisher_id = $1 AND status = 'reserved'`, testCaller.PublisherID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if _, err := f.redemptions.ExpireReservations(ctx, now, 1000); err != nil || open() != 2 {
		t.Fatalf("before expiry: %d open, %v", open(), err)
	}
	if n, err := f.redemptions.ExpireReservations(ctx, now.Add(testSettings.TTL), 1); err != nil || n != 1 {
		t.Fatalf("batch of one: %d, %v", n, err)
	}
	for i := 0; i < 10 && open() > 0; i++ {
		if _, err := f.redemptions.ExpireReservations(ctx, now.Add(testSettings.TTL), 1000); err != nil {
			t.Fatal(err)
		}
	}
	if open() != 0 {
		t.Fatalf("%d reservations still open after expiry", open())
	}
}

func TestAnotherPublisherCannotTouchARedemption(t *testing.T) {
	f := newFixture(t, 1000)
	ctx := context.Background()
	now := time.Now()
	r, err := f.reserve(t, "alice", "order-1", 1, now)
	if err != nil {
		t.Fatal(err)
	}
	sandbox := models.Caller{PublisherID: testCaller.PublisherID, Environment: "sandbox"}
	other := models.Caller{PublisherID: "pub_other", Environment: "live"}
	for _, c := range []models.Caller{sandbox, other} {
		if _, err := f.redemptions.Confirm(ctx, c, r.Redemption.ID, nil, now); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("confirm by %+v: %v", c, err)
		}
		if _, err := f.redemptions.Cancel(ctx, c, r.Redemption.ID, now); !errors.Is(err, models.ErrNotFound) {
			t.Fatalf("cancel by %+v: %v", c, err)
		}
	}
	if _, err := f.redemptions.Confirm(ctx, testCaller, "rdm_missing", nil, now); !errors.Is(err, models.ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
}

func TestConfirmIsUndoneWhenItCannotBeReported(t *testing.T) {
	f := newFixture(t, 1000)
	ctx := context.Background()
	now := time.Now()
	r, err := f.reserve(t, "alice", "order-report", 3, now)
	if err != nil {
		t.Fatal(err)
	}
	failure := errors.New("outbox unavailable")
	f.notices.failWith = failure
	if _, err := f.redemptions.Confirm(ctx, testCaller, r.Redemption.ID, nil, now); !errors.Is(err, failure) {
		t.Fatalf("confirm: %v, want the report's failure", err)
	}
	var status string
	if err := f.pool.QueryRow(ctx, `SELECT status FROM redemptions WHERE id = $1`, r.Redemption.ID).Scan(&status); err != nil || status != models.StatusReserved {
		t.Fatalf("status %q, %v; the confirm should have rolled back", status, err)
	}
}
