package rules_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

func TestValidateNewUserChecksRoleAndScope(t *testing.T) {
	cases := []struct {
		name string
		in   models.NewDashboardUser
		want error
	}{
		{"super admin", models.NewDashboardUser{Name: " Asha ", Role: models.RoleSuperAdmin}, nil},
		{"brand user", models.NewDashboardUser{Name: "Mango", Role: models.RoleBrand, BrandID: "brd_1"}, nil},
		{"publisher user", models.NewDashboardUser{Name: "Shoply", Role: models.RolePublisher, PublisherID: "pub_1"}, nil},
		{"empty name", models.NewDashboardUser{Name: "  ", Role: models.RoleSuperAdmin}, models.ErrInvalidName},
		{"long name", models.NewDashboardUser{Name: strings.Repeat("a", models.MaxNameLength+1), Role: models.RoleSuperAdmin}, models.ErrInvalidName},
		{"unknown role", models.NewDashboardUser{Name: "A", Role: "owner"}, models.ErrInvalidRole},
		{"super admin with brand", models.NewDashboardUser{Name: "A", Role: models.RoleSuperAdmin, BrandID: "brd_1"}, models.ErrInvalidScope},
		{"brand without brand", models.NewDashboardUser{Name: "A", Role: models.RoleBrand}, models.ErrInvalidScope},
		{"brand with publisher too", models.NewDashboardUser{Name: "A", Role: models.RoleBrand, BrandID: "brd_1", PublisherID: "pub_1"}, models.ErrInvalidScope},
		{"publisher without publisher", models.NewDashboardUser{Name: "A", Role: models.RolePublisher}, models.ErrInvalidScope},
		{"publisher with brand too", models.NewDashboardUser{Name: "A", Role: models.RolePublisher, BrandID: "brd_1", PublisherID: "pub_1"}, models.ErrInvalidScope},
	}
	for _, c := range cases {
		got, err := rules.ValidateNewUser(c.in)
		if !errors.Is(err, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, err, c.want)
		}
		if err == nil && got.Name != strings.TrimSpace(c.in.Name) {
			t.Errorf("%s: name not trimmed: %q", c.name, got.Name)
		}
	}
}

func TestTokensAreRandomPrefixedAndHashed(t *testing.T) {
	a, b := rules.NewToken(), rules.NewToken()
	if a == b || !strings.HasPrefix(a, models.TokenPrefix) || len(a) != len(models.TokenPrefix)+64 {
		t.Fatalf("tokens %q and %q", a, b)
	}
	if rules.HashToken(a) == rules.HashToken(b) || rules.HashToken(a) != rules.HashToken(a) || strings.Contains(rules.HashToken(a), a) {
		t.Fatal("hash must be stable, distinct and not hold the token")
	}
	if got := rules.VisibleTokenPrefix(a); got != a[:len(models.TokenPrefix)+6] {
		t.Fatalf("prefix %q", got)
	}
	if got := rules.VisibleTokenPrefix("mdt_ab"); got != "mdt_ab" {
		t.Fatalf("short token prefix %q", got)
	}
}

func TestIsBootstrapToken(t *testing.T) {
	if !rules.IsBootstrapToken("secret", "secret") {
		t.Fatal("same token must match")
	}
	for _, given := range []string{"", "secre", "secretx"} {
		if rules.IsBootstrapToken(given, "secret") {
			t.Fatalf("%q matched", given)
		}
	}
	if rules.IsBootstrapToken("", "") {
		t.Fatal("an unset bootstrap token must match nothing")
	}
}

func TestHasRole(t *testing.T) {
	brand := models.Actor{Role: models.RoleBrand}
	if !rules.HasRole(brand, []string{models.RoleSuperAdmin, models.RoleBrand}) || rules.HasRole(brand, []string{models.RoleSuperAdmin}) {
		t.Fatal("role check wrong")
	}
}

func TestCleanReason(t *testing.T) {
	if got, err := rules.CleanReason("  bad creative  "); err != nil || got != "bad creative" {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, bad := range []string{"", "   ", strings.Repeat("x", models.MaxReasonLength+1)} {
		if _, err := rules.CleanReason(bad); !errors.Is(err, models.ErrInvalidReason) {
			t.Fatalf("%q: %v", bad, err)
		}
	}
}

func TestPageSize(t *testing.T) {
	if rules.PageSize(0, 20, 100) != 20 || rules.PageSize(500, 20, 100) != 100 || rules.PageSize(5, 20, 100) != 5 {
		t.Fatal("page size wrong")
	}
}

func TestRouteTargetReadsPathValues(t *testing.T) {
	values := map[string]string{"campaignId": "cmp_1", "rest": "a/b"}
	got := rules.RouteTarget("POST /v1/admin/campaigns/{campaignId}/approve", func(n string) string { return values[n] })
	if len(got) != 1 || got["campaignId"] != "cmp_1" {
		t.Fatalf("got %v", got)
	}
	if got := rules.RouteTarget("GET /files/{rest...}", func(n string) string { return values[n] }); got["rest"] != "a/b" {
		t.Fatalf("wildcard: %v", got)
	}
	if got := rules.RouteTarget("POST /v1/admin/brands", nil); len(got) != 0 {
		t.Fatalf("no params: %v", got)
	}
	if rules.RoutePath("POST /v1/admin/brands") != "/v1/admin/brands" || rules.RoutePath("/x") != "/x" {
		t.Fatal("route path wrong")
	}
}

func TestNewIDHasPrefix(t *testing.T) {
	if id := rules.NewID(models.IDPrefixDashboardUser); !strings.HasPrefix(id, "dsh_") || len(id) != 4+24 {
		t.Fatalf("id %q", id)
	}
}
