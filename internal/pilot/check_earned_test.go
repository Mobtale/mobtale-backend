package pilot

import (
	"context"
	"net/http"
	"testing"
)

func TestCheckEarnedWantsTheRewardOnce(t *testing.T) {
	run, api := afterGig(t)
	if err := run.CheckEarned(context.Background()); err != nil {
		t.Fatal(err)
	}
	api.override("GET /v1/credits/transactions", statusAnswer(http.StatusOK, `{"items":[{"type":"earned","amountCredits":5},{"type":"earned","amountCredits":5}]}`))
	if err := run.CheckEarned(context.Background()); err == nil {
		t.Fatal("two earned items passed")
	}
	api.override("GET /v1/credits/balance", statusAnswer(http.StatusOK, `{"balanceCredits":10,"reservedCredits":0,"availableCredits":10}`))
	if err := run.CheckEarned(context.Background()); err == nil {
		t.Fatal("a doubled balance passed")
	}
}
