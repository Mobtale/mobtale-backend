package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
)

func TestNotificationsPageAndCountUnreadPerUser(t *testing.T) {
	notices, pool := newTestNotices(t)
	ctx := context.Background()
	owner := models.Owner{Kind: models.OwnerPublisher, ID: uniqueID("pub_ntf_")}
	other := models.Owner{Kind: models.OwnerPublisher, ID: uniqueID("pub_ntf_")}
	start := time.Now().Add(-time.Hour)
	for i, key := range []string{"a", "b", "c"} {
		note := models.NewNotification{Owner: owner, Kind: models.KindPayoutRecorded, Title: "Payout " + key, Body: "b", DedupeKey: owner.ID + key}
		if err := notices.Notify(ctx, pool, note, start.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	if err := notices.Notify(ctx, pool, models.NewNotification{Owner: owner, Kind: models.KindPayoutRecorded, Title: "again", Body: "b", DedupeKey: owner.ID + "a"}, start); err != nil {
		t.Fatal(err)
	}
	if err := notices.Notify(ctx, pool, models.NewNotification{Owner: other, Kind: models.KindPayoutRecorded, Title: "theirs", Body: "b", DedupeKey: other.ID}, start); err != nil {
		t.Fatal(err)
	}

	alice := models.Viewer{UserID: uniqueID("dsh_"), Owner: owner}
	bob := models.Viewer{UserID: uniqueID("dsh_"), Owner: owner}
	first, err := notices.Notifications(ctx, alice, models.PageRequest{})
	if err != nil || len(first.Items) != 2 || first.Items[0].Title != "Payout c" || first.UnreadCount != 3 || first.NextCursor == "" {
		t.Fatalf("first page: %+v, %v", first, err)
	}
	second, err := notices.Notifications(ctx, alice, models.PageRequest{Cursor: first.NextCursor})
	if err != nil || len(second.Items) != 1 || second.Items[0].Title != "Payout a" || second.NextCursor != "" {
		t.Fatalf("second page: %+v, %v", second, err)
	}

	if err := notices.MarkAllRead(ctx, alice, time.Now()); err != nil {
		t.Fatal(err)
	}
	if read, _ := notices.Notifications(ctx, alice, models.PageRequest{}); read.UnreadCount != 0 {
		t.Fatalf("alice after marking read: %d", read.UnreadCount)
	}
	if err := notices.MarkAllRead(ctx, alice, start); err != nil {
		t.Fatal(err)
	}
	if read, _ := notices.Notifications(ctx, alice, models.PageRequest{}); read.UnreadCount != 0 {
		t.Fatalf("an older mark moved alice's seen time back: %d", read.UnreadCount)
	}
	if teammate, _ := notices.Notifications(ctx, bob, models.PageRequest{}); teammate.UnreadCount != 3 {
		t.Fatalf("bob's unread count changed with alice's: %d", teammate.UnreadCount)
	}
	if _, err := notices.Notifications(ctx, alice, models.PageRequest{Cursor: "nope"}); !errors.Is(err, models.ErrInvalidCursor) {
		t.Fatalf("bad cursor: %v", err)
	}
}

func TestAnnouncementsReachTheirAudience(t *testing.T) {
	notices, _ := newTestNotices(t)
	ctx := context.Background()
	now := time.Now()
	forPublishers, err := notices.PostAnnouncement(ctx, "dsh_admin", models.NewAnnouncement{Audience: models.AudiencePublishers, Title: " New payout dates ", Body: "From January."}, now)
	if err != nil || forPublishers.Title != "New payout dates" {
		t.Fatalf("post: %+v, %v", forPublishers, err)
	}
	forBrands, err := notices.PostAnnouncement(ctx, "dsh_admin", models.NewAnnouncement{Audience: models.AudienceBrands, Title: "Brand news", Body: "Hi."}, now.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	publisher := models.Viewer{UserID: "dsh_p", Owner: models.Owner{Kind: models.OwnerPublisher, ID: "pub_x"}, Audience: models.AudiencePublishers}
	page, err := notices.Announcements(ctx, publisher, models.PageRequest{Limit: 3})
	if err != nil || len(page.Items) == 0 || page.Items[0].ID != forPublishers.ID {
		t.Fatalf("publisher sees %+v, %v", page, err)
	}
	for _, a := range page.Items {
		if a.ID == forBrands.ID {
			t.Fatal("a publisher sees a brands-only announcement")
		}
	}
	mobtale := models.Viewer{UserID: "dsh_a", Owner: models.Owner{Kind: models.OwnerMobtale}}
	if all, _ := notices.Announcements(ctx, mobtale, models.PageRequest{}); len(all.Items) == 0 || all.Items[0].ID != forBrands.ID {
		t.Fatalf("Mobtale sees %+v", all)
	}
	if _, err := notices.PostAnnouncement(ctx, "dsh_admin", models.NewAnnouncement{Audience: "users", Title: "T", Body: "B"}, now); !errors.Is(err, models.ErrInvalidAnnouncement) {
		t.Fatalf("bad audience: %v", err)
	}
}
