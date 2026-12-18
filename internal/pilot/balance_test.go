package pilot

import (
	"context"
	"testing"
)

func TestBalanceReadsTheWalletWithTheSecret(t *testing.T) {
	run, _ := afterGig(t)
	b, err := run.balance(context.Background())
	if err != nil || b.BalanceCredits != 5 || b.AvailableCredits != 5 || b.ReservedCredits != 0 {
		t.Fatalf("balance %+v, %v", b, err)
	}
}
