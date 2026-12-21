package services_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestAPublisherManagesOnlyItsOwnAppsPlacementsAndKeys(t *testing.T) {
	tenancy, _ := newTestTenancy(t)
	ctx := context.Background()
	owner, err := tenancy.CreatePublisher(ctx, "Owner")
	if err != nil {
		t.Fatal(err)
	}
	stranger, err := tenancy.CreatePublisher(ctx, "Stranger")
	if err != nil {
		t.Fatal(err)
	}
	app, err := tenancy.CreateApp(ctx, owner.ID, "Owner Android", "android")
	if err != nil {
		t.Fatal(err)
	}

	placement, err := tenancy.CreatePublisherPlacement(ctx, owner.ID, app.ID, "Earn tab", []string{"video_poll"})
	if err != nil || placement.AppID != app.ID {
		t.Fatalf("create placement: %+v, %v", placement, err)
	}
	if _, err := tenancy.CreatePublisherPlacement(ctx, stranger.ID, app.ID, "Mine", []string{"video_poll"}); !errors.Is(err, models.ErrAppNotFound) {
		t.Fatalf("a stranger adds a placement: %v", err)
	}

	paused, err := tenancy.SetPublisherPlacementPaused(ctx, owner.ID, placement.ID, true)
	if err != nil || paused.PausedAt == nil {
		t.Fatalf("pause: %+v, %v", paused, err)
	}
	if again, err := tenancy.SetPublisherPlacementPaused(ctx, owner.ID, placement.ID, true); err != nil || !again.PausedAt.Equal(*paused.PausedAt) {
		t.Fatalf("pausing twice moved the pause time: %+v, %v", again, err)
	}
	if resumed, err := tenancy.SetPublisherPlacementPaused(ctx, owner.ID, placement.ID, false); err != nil || resumed.PausedAt != nil {
		t.Fatalf("resume: %+v, %v", resumed, err)
	}
	if _, err := tenancy.SetPublisherPlacementPaused(ctx, stranger.ID, placement.ID, true); !errors.Is(err, models.ErrPlacementNotFound) {
		t.Fatalf("a stranger pauses: %v", err)
	}

	issued, err := tenancy.IssuePublisherCredential(ctx, owner.ID, app.ID, "sandbox")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tenancy.PublisherAppCredentials(ctx, stranger.ID, app.ID); !errors.Is(err, models.ErrAppNotFound) {
		t.Fatalf("a stranger lists keys: %v", err)
	}
	if _, err := tenancy.RevokePublisherCredential(ctx, stranger.ID, issued.Credential.ID); !errors.Is(err, models.ErrCredentialNotFound) {
		t.Fatalf("a stranger revokes a key: %v", err)
	}
	if revoked, err := tenancy.RevokePublisherCredential(ctx, owner.ID, issued.Credential.ID); err != nil || revoked.RevokedAt == nil {
		t.Fatalf("revoke: %+v, %v", revoked, err)
	}
}
