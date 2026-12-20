package rules_test

import (
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
	"github.com/Mobtale/mobtale-backend/internal/payouts/rules"
)

func TestCursorRoundTrips(t *testing.T) {
	in := models.PageCursor{CreatedAt: time.Date(2026, 12, 18, 18, 30, 0, 123456000, time.UTC), ID: "pay_abc"}
	out, err := rules.DecodeCursor(rules.EncodeCursor(in))
	if err != nil || !out.CreatedAt.Equal(in.CreatedAt) || out.ID != in.ID {
		t.Fatalf("round trip = %+v, %v", out, err)
	}
}

func TestDecodeCursorRejectsGarbage(t *testing.T) {
	encode := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	for _, cursor := range []string{"!!!", encode("no separator"), encode("yesterday|pay_1"), encode("2026-12-18T00:00:00Z|")} {
		if _, err := rules.DecodeCursor(cursor); !errors.Is(err, models.ErrInvalidCursor) {
			t.Errorf("DecodeCursor(%q) = %v, want ErrInvalidCursor", cursor, err)
		}
	}
}
