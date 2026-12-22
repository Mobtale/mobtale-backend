package services_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/services"
)

func TestTwoOwnersRemovingEachOtherAtOnceLeaveOneOwner(t *testing.T) {
	admin, pool := newTestAdmin(t)
	ctx := context.Background()
	now := time.Now()
	for round := 0; round < 10; round++ {
		publisherID := newTenant(t, pool, "publishers", "pub_race_")
		owners := make([]models.Actor, 2)
		for i := range owners {
			invited, err := admin.Invite(ctx, models.NewInvite{Name: "Owner", Email: uniqueEmail("race"), Role: models.RolePublisher, PublisherID: publisherID, TeamRole: models.TeamOwner}, now)
			if err != nil {
				t.Fatal(err)
			}
			owners[i] = models.Actor{ID: invited.User.ID, Role: models.RolePublisher, PublisherID: publisherID, TeamRole: models.TeamOwner}
		}
		remove := func(by, whom models.Actor) error {
			if round%2 == 0 {
				_, err := admin.SetTeammateRole(ctx, by, whom.ID, models.TeamViewer)
				return err
			}
			_, err := admin.DisableTeammate(ctx, by, whom.ID, now)
			return err
		}
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i := range owners {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				errs[i] = remove(owners[i], owners[1-i])
			}(i)
		}
		wg.Wait()
		succeeded := 0
		for _, err := range errs {
			switch {
			case err == nil:
				succeeded++
			case errors.Is(err, models.ErrNotTeamOwner), errors.Is(err, models.ErrLastOwner):
			default:
				t.Fatalf("round %d: unexpected error %v", round, err)
			}
		}
		if succeeded != 1 {
			t.Fatalf("round %d: %d removals went through: %v", round, succeeded, errs)
		}
		if n := activeOwners(t, admin, owners); n != 1 {
			t.Fatalf("round %d: %d active owners left", round, n)
		}
	}
}

func activeOwners(t *testing.T, admin *services.Admin, owners []models.Actor) int {
	t.Helper()
	n := 0
	for _, o := range owners {
		team, err := admin.Team(context.Background(), o)
		if err != nil {
			t.Fatal(err)
		}
		for _, u := range team {
			if u.ID == o.ID && u.TeamRole == models.TeamOwner && u.DisabledAt == nil {
				n++
			}
		}
	}
	return n
}

func TestAnOwnerWhoLostTheRoleCanNoLongerManageTheTeam(t *testing.T) {
	admin, pool := newTestAdmin(t)
	ctx := context.Background()
	now := time.Now()
	publisherID := newTenant(t, pool, "publishers", "pub_stale_")
	actors := make([]models.Actor, 3)
	for i, role := range []string{models.TeamOwner, models.TeamOwner, models.TeamViewer} {
		invited, err := admin.Invite(ctx, models.NewInvite{Name: "Member", Email: uniqueEmail("stale"), Role: models.RolePublisher, PublisherID: publisherID, TeamRole: role}, now)
		if err != nil {
			t.Fatal(err)
		}
		actors[i] = models.Actor{ID: invited.User.ID, Role: models.RolePublisher, PublisherID: publisherID, TeamRole: role}
	}
	if _, err := admin.SetTeammateRole(ctx, actors[0], actors[1].ID, models.TeamEditor); err != nil {
		t.Fatal(err)
	}
	stale := actors[1]
	if _, err := admin.SetTeammateRole(ctx, stale, actors[2].ID, models.TeamOwner); !errors.Is(err, models.ErrNotTeamOwner) {
		t.Fatalf("an owner who was made an editor still set a role: %v", err)
	}
	if _, err := admin.DisableTeammate(ctx, stale, actors[2].ID, now); !errors.Is(err, models.ErrNotTeamOwner) {
		t.Fatalf("an owner who was made an editor still disabled someone: %v", err)
	}
}
