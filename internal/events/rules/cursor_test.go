package rules

import (
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestCursorRoundTrips(t *testing.T) {
	want := models.PageCursor{At: time.Date(2026, 12, 21, 10, 30, 0, 123456000, time.UTC), ID: "eng_1"}
	got, err := DecodeCursor(EncodeCursor(want))
	if err != nil || !got.At.Equal(want.At) || got.ID != want.ID {
		t.Fatalf("round trip = %+v, %v; want %+v", got, err, want)
	}
}

func TestDecodeCursorRejectsWhatNoPageMade(t *testing.T) {
	for _, cursor := range []string{"!!", "bm8tYmFy", "MjAyNi0xMi0yMVQxMDozMDowMFp8"} {
		if _, err := DecodeCursor(cursor); !errors.Is(err, models.ErrInvalidTransactionFilter) {
			t.Errorf("DecodeCursor(%q) = %v", cursor, err)
		}
	}
}
