package pilot

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPollUntilStopsWhenDone(t *testing.T) {
	calls := 0
	err := pollUntil(context.Background(), time.Millisecond, time.Second, "thing", func(context.Context) (bool, error) {
		calls++
		return calls == 3, nil
	})
	if err != nil || calls != 3 {
		t.Fatalf("err %v after %d calls, want done on the third", err, calls)
	}
}

func TestPollUntilStopsOnAnErrorOrTheTimeout(t *testing.T) {
	boom := errors.New("boom")
	if err := pollUntil(context.Background(), time.Millisecond, time.Second, "thing", func(context.Context) (bool, error) { return false, boom }); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if err := pollUntil(context.Background(), time.Millisecond, 20*time.Millisecond, "thing", func(context.Context) (bool, error) { return false, nil }); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want the deadline", err)
	}
}
