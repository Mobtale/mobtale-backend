package rules_test

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func TestCursorRoundTrips(t *testing.T) {
	in := models.PageCursor{CreatedAt: time.Date(2026, 12, 17, 18, 30, 0, 123456000, time.UTC), ID: "cmp_abc"}
	out, err := rules.DecodeCursor(rules.EncodeCursor(in))
	if err != nil || !out.CreatedAt.Equal(in.CreatedAt) || out.ID != in.ID {
		t.Fatalf("round trip = %+v, %v", out, err)
	}
}

func TestDecodeCursorRejectsGarbage(t *testing.T) {
	encode := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	for _, cursor := range []string{"!!!", encode("no separator"), encode("yesterday|cmp_1"), encode("2026-12-17T00:00:00Z|")} {
		_, err := rules.DecodeCursor(cursor)
		wantErr(t, cursor, err, models.ErrInvalidListFilter)
	}
}
