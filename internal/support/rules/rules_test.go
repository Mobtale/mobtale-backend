package rules_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
	"github.com/Mobtale/mobtale-backend/internal/support/rules"
)

func TestCleanTicket(t *testing.T) {
	got, err := rules.CleanTicket(models.NewTicket{Subject: "  SDK crash  ", Topic: "integration", Body: " It crashes on start. "})
	if err != nil || got.Subject != "SDK crash" || got.Body != "It crashes on start." {
		t.Fatalf("got %+v, %v", got, err)
	}
	for _, bad := range []models.NewTicket{
		{Subject: "", Topic: "integration", Body: "b"},
		{Subject: "s", Topic: "billing", Body: "b"},
		{Subject: "s", Topic: "other", Body: "   "},
		{Subject: strings.Repeat("s", models.SubjectMaxRunes+1), Topic: "other", Body: "b"},
	} {
		if _, err := rules.CleanTicket(bad); !errors.Is(err, models.ErrInvalidTicket) {
			t.Errorf("%+v: %v", bad, err)
		}
	}
	if _, err := rules.CleanBody(strings.Repeat("x", models.BodyMaxRunes+1)); !errors.Is(err, models.ErrInvalidMessage) {
		t.Fatalf("long body: %v", err)
	}
}

func TestStatusAfterReplyAndCanSee(t *testing.T) {
	if rules.StatusAfterReply(true) != models.StatusAnswered || rules.StatusAfterReply(false) != models.StatusOpen {
		t.Fatal("status after reply")
	}
	ticket := models.Ticket{Owner: models.Owner{Kind: models.OwnerPublisher, ID: "pub_1"}}
	cases := []struct {
		caller models.Caller
		want   bool
	}{
		{models.Caller{Mobtale: true}, true},
		{models.Caller{Owner: models.Owner{Kind: models.OwnerPublisher, ID: "pub_1"}}, true},
		{models.Caller{Owner: models.Owner{Kind: models.OwnerPublisher, ID: "pub_2"}}, false},
		{models.Caller{Owner: models.Owner{Kind: models.OwnerBrand, ID: "pub_1"}}, false},
		{models.Caller{}, false},
	}
	for _, c := range cases {
		if got := rules.CanSee(c.caller, ticket); got != c.want {
			t.Errorf("%+v: %v", c.caller, got)
		}
	}
}

func TestCursorRoundTrips(t *testing.T) {
	want := models.PageCursor{UpdatedAt: time.Date(2026, 12, 21, 9, 0, 0, 5000, time.UTC), ID: "tkt_1"}
	got, err := rules.DecodeCursor(rules.EncodeCursor(want))
	if err != nil || !got.UpdatedAt.Equal(want.UpdatedAt) || got.ID != want.ID {
		t.Fatalf("got %+v, %v", got, err)
	}
	if _, err := rules.DecodeCursor("bm8"); !errors.Is(err, models.ErrInvalidCursor) {
		t.Fatalf("bad cursor: %v", err)
	}
}
