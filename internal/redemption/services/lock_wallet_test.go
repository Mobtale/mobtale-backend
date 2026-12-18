package services_test

import (
	"context"
	"testing"
	"time"
)

func TestLockWalletMakesReservationsWait(t *testing.T) {
	f := newFixture(t, 1000)
	ctx := context.Background()
	tx, err := f.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if err := f.redemptions.LockWallet(ctx, tx, "pu_alice"); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := f.reserve(t, "alice", "order-locked", 2, time.Now())
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("reserve ran while the wallet was locked: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("reserve after the lock: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("reserve still waiting after the lock ended")
	}
}
