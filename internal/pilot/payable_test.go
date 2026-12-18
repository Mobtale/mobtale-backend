package pilot

import (
	"context"
	"testing"
)

func TestPayableReadsWhatThePublisherIsOwed(t *testing.T) {
	run, _ := afterGig(t)
	if err := run.Redeem(context.Background()); err != nil {
		t.Fatal(err)
	}
	p, err := run.payable(context.Background())
	if err != nil || p.OwedPaise != 550 || p.RedeemedPaise != 300 || p.RevenueSharePaise != 250 {
		t.Fatalf("payable %+v, %v", p, err)
	}
}
