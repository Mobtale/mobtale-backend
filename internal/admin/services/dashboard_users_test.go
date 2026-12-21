package services_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

func TestBootstrapTokenActsAsSuperAdmin(t *testing.T) {
	admin, _ := newTestAdmin(t)
	actor, err := admin.Authenticate(context.Background(), testBootstrapToken)
	if err != nil || actor.ID != models.BootstrapActorID || actor.Role != models.RoleSuperAdmin {
		t.Fatalf("got %+v, %v", actor, err)
	}
	for _, token := range []string{"", "wrong", testBootstrapToken + "x", models.TokenPrefix + strings.Repeat("0", 64)} {
		if _, err := admin.Authenticate(context.Background(), token); !errors.Is(err, models.ErrInvalidToken) {
			t.Fatalf("%q: %v", token, err)
		}
	}
}

func TestAuthorizeChecksRole(t *testing.T) {
	admin, pool := newTestAdmin(t)
	ctx := context.Background()
	publisherID := newTenant(t, pool, "publishers", "pub_adm_")
	issued, err := admin.CreateDashboardUser(ctx, models.NewDashboardUser{Name: "Shoply", Role: models.RolePublisher, PublisherID: publisherID}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Authorize(ctx, issued.Token, []string{models.RoleSuperAdmin}, false); !errors.Is(err, models.ErrForbidden) {
		t.Fatalf("publisher user on a super admin route: %v", err)
	}
	actor, err := admin.Authorize(ctx, issued.Token, []string{models.RoleSuperAdmin, models.RolePublisher}, false)
	if err != nil || actor.PublisherID != publisherID {
		t.Fatalf("got %+v, %v", actor, err)
	}
	if _, err := admin.Authorize(ctx, "wrong", []string{models.RolePublisher}, false); !errors.Is(err, models.ErrInvalidToken) {
		t.Fatalf("bad token: %v", err)
	}
}

func TestDashboardUserSignsInUntilDisabled(t *testing.T) {
	admin, pool := newTestAdmin(t)
	ctx := context.Background()
	brandID := newTenant(t, pool, "brands", "brd_adm_")
	issued, err := admin.CreateDashboardUser(ctx, models.NewDashboardUser{Name: " Mango team ", Role: models.RoleBrand, BrandID: brandID}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if issued.User.Name != "Mango team" || !strings.HasPrefix(issued.Token, issued.User.TokenPrefix) || issued.User.DisabledAt != nil {
		t.Fatalf("issued %+v", issued.User)
	}
	var stored string
	if err := pool.QueryRow(ctx, `SELECT token_hash FROM dashboard_users WHERE id = $1`, issued.User.ID).Scan(&stored); err != nil || stored == issued.Token {
		t.Fatalf("the token itself must not be stored: %v", err)
	}

	actor, err := admin.Authenticate(ctx, issued.Token)
	if err != nil || actor.ID != issued.User.ID || actor.Role != models.RoleBrand || actor.BrandID != brandID || actor.PublisherID != "" {
		t.Fatalf("got %+v, %v", actor, err)
	}

	disabled, err := admin.DisableDashboardUser(ctx, issued.User.ID, time.Now())
	if err != nil || disabled.DisabledAt == nil {
		t.Fatalf("disable: %+v, %v", disabled, err)
	}
	again, err := admin.DisableDashboardUser(ctx, issued.User.ID, time.Now().Add(time.Hour))
	if err != nil || !again.DisabledAt.Equal(*disabled.DisabledAt) {
		t.Fatalf("disabling twice must keep the first time: %+v, %v", again, err)
	}
	if _, err := admin.Authenticate(ctx, issued.Token); !errors.Is(err, models.ErrInvalidToken) {
		t.Fatalf("disabled user signed in: %v", err)
	}
	if _, err := admin.DisableDashboardUser(ctx, "dsh_missing", time.Now()); !errors.Is(err, models.ErrUserNotFound) {
		t.Fatalf("unknown user: %v", err)
	}
}

func TestCreateDashboardUserRefusesBadInputAndUnknownTenants(t *testing.T) {
	admin, _ := newTestAdmin(t)
	ctx := context.Background()
	cases := []struct {
		in   models.NewDashboardUser
		want error
	}{
		{models.NewDashboardUser{Name: "", Role: models.RoleSuperAdmin}, models.ErrInvalidName},
		{models.NewDashboardUser{Name: "A", Role: "owner"}, models.ErrInvalidRole},
		{models.NewDashboardUser{Name: "A", Role: models.RoleBrand}, models.ErrInvalidScope},
		{models.NewDashboardUser{Name: "A", Role: models.RoleBrand, BrandID: "brd_missing"}, models.ErrBrandNotFound},
		{models.NewDashboardUser{Name: "A", Role: models.RolePublisher, PublisherID: "pub_missing"}, models.ErrPublisherNotFound},
	}
	for _, c := range cases {
		if _, err := admin.CreateDashboardUser(ctx, c.in, time.Now()); !errors.Is(err, c.want) {
			t.Errorf("%+v: got %v, want %v", c.in, err, c.want)
		}
	}
}

func TestListDashboardUsersPagesInIDOrder(t *testing.T) {
	admin, pool := newTestAdmin(t)
	ctx := context.Background()
	publisherID := newTenant(t, pool, "publishers", "pub_adm_")
	made, first := map[string]bool{}, ""
	for range 3 {
		issued, err := admin.CreateDashboardUser(ctx, models.NewDashboardUser{Name: "Shoply", Role: models.RolePublisher, PublisherID: publisherID}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		made[issued.User.ID] = true
		if first == "" || issued.User.ID < first {
			first = issued.User.ID
		}
	}
	// Start just before this test's first id, so older runs' users are skipped.
	seen, last, after := 0, "", first[:len(first)-1]
	for pages := 0; seen < 3; pages++ {
		if pages > 100 {
			t.Fatal("paging never ended")
		}
		page, err := admin.ListDashboardUsers(ctx, models.DashboardUserFilter{After: after})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Users) > testPageSizeDefault {
			t.Fatalf("page of %d over the default %d", len(page.Users), testPageSizeDefault)
		}
		for _, u := range page.Users {
			if u.ID <= last {
				t.Fatalf("%s listed after %s", u.ID, last)
			}
			last = u.ID
			if made[u.ID] {
				seen++
			}
		}
		if page.NextAfter == "" {
			break
		}
		after = page.NextAfter
	}
	if seen != 3 {
		t.Fatalf("saw %d of this test's 3 users", seen)
	}
	big, err := admin.ListDashboardUsers(ctx, models.DashboardUserFilter{Limit: 1000})
	if err != nil || len(big.Users) > testPageSizeMax {
		t.Fatalf("limit must stop at the max: %d, %v", len(big.Users), err)
	}
}
