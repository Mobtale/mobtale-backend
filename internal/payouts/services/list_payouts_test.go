package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

func TestListPayoutsPagesNewestFirstForOnePublisher(t *testing.T) {
	s, l, pool := newTestPayouts(t)
	ctx := context.Background()
	pub, _, _, _ := owedPublisher(t, l, pool, 0, 5000)
	other, _, _, _ := owedPublisher(t, l, pool, 0, 5000)
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	for i, ref := range []string{"UTR-1", "UTR-2", "UTR-3"} {
		if _, err := s.PayOut(ctx, pub, ref, 100, start.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.PayOut(ctx, other, "UTR-other", 100, start); err != nil {
		t.Fatal(err)
	}

	first, err := s.ListPayouts(ctx, pub, models.PageRequest{})
	if err != nil || len(first.Items) != 2 || first.Items[0].PayoutRef != "UTR-3" || first.Items[1].PayoutRef != "UTR-2" || first.NextCursor == "" {
		t.Fatalf("first page: %+v, %v", first, err)
	}
	second, err := s.ListPayouts(ctx, pub, models.PageRequest{Cursor: first.NextCursor})
	if err != nil || len(second.Items) != 1 || second.Items[0].PayoutRef != "UTR-1" || second.NextCursor != "" {
		t.Fatalf("second page: %+v, %v", second, err)
	}
	if capped, err := s.ListPayouts(ctx, pub, models.PageRequest{Limit: 50}); err != nil || len(capped.Items) != 3 {
		t.Fatalf("a large limit is capped at the max of 3: %+v, %v", capped, err)
	}
	if _, err := s.ListPayouts(ctx, pub, models.PageRequest{Cursor: "not-a-cursor"}); !errors.Is(err, models.ErrInvalidCursor) {
		t.Fatalf("bad cursor: %v", err)
	}
	if none, err := s.ListPayouts(ctx, "pub_missing", models.PageRequest{}); err != nil || len(none.Items) != 0 {
		t.Fatalf("unknown publisher: %+v, %v", none, err)
	}
}
