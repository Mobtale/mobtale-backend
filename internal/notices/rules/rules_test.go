package rules_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
	"github.com/Mobtale/mobtale-backend/internal/notices/rules"
)

func TestCursorRoundTrips(t *testing.T) {
	want := models.PageCursor{CreatedAt: time.Date(2026, 12, 21, 8, 0, 0, 123000, time.UTC), ID: "ntf_1"}
	got, err := rules.DecodeCursor(rules.EncodeCursor(want))
	if err != nil || got == nil || !got.CreatedAt.Equal(want.CreatedAt) || got.ID != want.ID {
		t.Fatalf("got %+v, %v", got, err)
	}
	if none, err := rules.DecodeCursor(""); none != nil || err != nil {
		t.Fatalf("empty cursor: %+v, %v", none, err)
	}
	for _, bad := range []string{"%%%", "bm8tYmFy", "eHw"} {
		if _, err := rules.DecodeCursor(bad); !errors.Is(err, models.ErrInvalidCursor) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestCleanAnnouncement(t *testing.T) {
	got, err := rules.CleanAnnouncement(models.NewAnnouncement{Audience: "publishers", Title: "  Diwali boost  ", Body: " Higher rewards this week. "})
	if err != nil || got.Title != "Diwali boost" || got.Body != "Higher rewards this week." {
		t.Fatalf("got %+v, %v", got, err)
	}
	bad := []models.NewAnnouncement{
		{Audience: "users", Title: "T", Body: "B"},
		{Audience: "brands", Title: "   ", Body: "B"},
		{Audience: "brands", Title: "T", Body: ""},
		{Audience: "brands", Title: strings.Repeat("x", models.TitleMaxRunes+1), Body: "B"},
		{Audience: "brands", Title: "T", Body: strings.Repeat("x", models.BodyMaxRunes+1)},
	}
	for _, a := range bad {
		if _, err := rules.CleanAnnouncement(a); !errors.Is(err, models.ErrInvalidAnnouncement) {
			t.Errorf("%+v: %v", a, err)
		}
	}
}

func TestAudiencesFor(t *testing.T) {
	if got := rules.AudiencesFor(models.AudienceBrands); !slices.Equal(got, []string{"everyone", "brands"}) {
		t.Fatalf("brands see %v", got)
	}
	if got := rules.AudiencesFor(""); len(got) != 3 {
		t.Fatalf("Mobtale sees %v", got)
	}
}

func TestPageSize(t *testing.T) {
	if rules.PageSize(0, 20, 100) != 20 || rules.PageSize(500, 20, 100) != 100 || rules.PageSize(5, 20, 100) != 5 {
		t.Fatal("page size")
	}
}
