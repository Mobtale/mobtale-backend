package pilot

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestAwaitMoneyWebhooksWantsAllThree(t *testing.T) {
	run, _ := afterGig(t)
	if err := run.Redeem(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := run.AwaitMoneyWebhooks(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestAwaitMoneyWebhooksTimesOutWithoutTheRedemption(t *testing.T) {
	run, _ := afterGig(t)
	run.settings.WaitTimeout = 20 * time.Millisecond
	run.redemptionID = "rdm_1"
	if err := run.AwaitMoneyWebhooks(context.Background()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want a timeout waiting for credits.redeemed", err)
	}
}
